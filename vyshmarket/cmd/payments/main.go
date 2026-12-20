package main

import (
	"log"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/Retry33/software-design/vyshmarket/internal/contracts"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/http"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/messaging"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/adapters/postgres"
	"github.com/Retry33/software-design/vyshmarket/internal/payments/application"
	"github.com/Retry33/software-design/vyshmarket/internal/platform/server"
)

func main() {
	if err := server.Run(build); err != nil {
		log.Fatal(err)
	}
}

func build(pool *pgxpool.Pool) server.Service {
	service := application.NewService(postgres.New(pool))
	return server.Service{
		HTTP:        httpapi.NewHandler(service),
		Incoming:    contracts.PaymentRequests,
		Outgoing:    contracts.PaymentResults,
		Handle:      messaging.NewConsumer(service).Handle,
		ProcessNext: service.ProcessNext,
	}
}
