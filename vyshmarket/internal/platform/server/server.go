package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Retry33/software-design/vyshmarket/internal/platform/outbox"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/rabbitmq"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/worker"
)

type Service struct {
	HTTP        http.Handler
	Incoming    string
	Outgoing    string
	Handle      rabbitmq.Handler
	ProcessNext func(context.Context) (bool, error)
}

func Run(build func(*pgxpool.Pool) Service) error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	databaseURL, brokerURL := os.Getenv("DATABASE_URL"), os.Getenv("AMQP_URL")
	if databaseURL == "" || brokerURL == "" {
		return errors.New("DATABASE_URL and AMQP_URL must be set")
	}
	pool, err := pgxpool.New(ctx, databaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()

	service := build(pool)
	var workers sync.WaitGroup
	start := func(name string, run func(context.Context) error) {
		workers.Add(1)
		go func() {
			defer workers.Done()
			worker.Retry(ctx, name, run)
		}()
	}
	start("publisher", func(ctx context.Context) error {
		return rabbitmq.PublishOutbox(ctx, brokerURL, service.Outgoing, outbox.NewStore(pool))
	})
	start("consumer", func(ctx context.Context) error {
		return rabbitmq.Consume(ctx, brokerURL, service.Incoming, service.Handle)
	})
	if service.ProcessNext != nil {
		start("inbox", func(ctx context.Context) error {
			return worker.Poll(ctx, service.ProcessNext)
		})
	}

	err = serveHTTP(ctx, service.HTTP, pool)
	stop()
	workers.Wait()
	return err
}

func serveHTTP(ctx context.Context, handler http.Handler, pool *pgxpool.Pool) error {
	mux := http.NewServeMux()
	mux.Handle("/", handler)
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()
		if err := pool.Ping(ctx); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	addr := os.Getenv("HTTP_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	server := &http.Server{
		Addr: addr, Handler: mux,
		ReadTimeout: 10 * time.Second, WriteTimeout: 15 * time.Second, IdleTimeout: time.Minute,
	}
	ended := make(chan error, 1)
	go func() {
		slog.Info("listening", "address", addr)
		ended <- server.ListenAndServe()
	}()
	select {
	case err := <-ended:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return server.Shutdown(shutdown)
	}
}
