package main

import (
	"log"
	"os"

	"vyshbuild/internal/db"
	"vyshbuild/internal/web"
	"vyshbuild/services/store/internal/adapters/filesystem"
	"vyshbuild/services/store/internal/adapters/httpapi"
	"vyshbuild/services/store/internal/adapters/postgres"
	"vyshbuild/services/store/internal/application"
)

func main() {
	dir := web.Env("DATA_DIR", "/data")
	if err := os.MkdirAll(dir, 0750); err != nil {
		log.Fatal(err)
	}
	pool := db.Open(postgres.Schema)
	defer pool.Close()
	s := application.Service{Files: filesystem.Directory(dir), Catalog: postgres.Catalog{Pool: pool}}
	web.Serve(httpapi.Routes(s))
}
