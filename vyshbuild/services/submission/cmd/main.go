package main

import (
	"vyshbuild/internal/db"
	"vyshbuild/internal/web"
	"vyshbuild/services/submission/internal/adapters/httpapi"
	"vyshbuild/services/submission/internal/adapters/postgres"
	"vyshbuild/services/submission/internal/application"
)

func main() {
	pool := db.Open(postgres.Schema)
	defer pool.Close()
	web.Serve(httpapi.Routes(application.Service{Repo: postgres.Repository{Pool: pool}}))
}
