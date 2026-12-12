package main

import (
	"time"

	"vyshbuild/internal/db"
	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
	"vyshbuild/services/analysis/internal/adapters/httpapi"
	"vyshbuild/services/analysis/internal/adapters/postgres"
	"vyshbuild/services/analysis/internal/adapters/store"
	"vyshbuild/services/analysis/internal/application"
	"vyshbuild/services/analysis/internal/domain"
)

func main() {
	pool := db.Open(postgres.Schema)
	defer pool.Close()
	s := application.Service{
		Files:   store.Client{HTTP: remote.New("store", web.Env("STORE_URL", "http://store:8080"), 4*time.Second)},
		Reports: postgres.Repository{Pool: pool},
		Rules:   []domain.Rule{domain.Module, domain.Sources, domain.Syntax, domain.EntryPoint},
	}
	web.Serve(httpapi.Routes(s))
}
