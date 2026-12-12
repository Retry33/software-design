package main

import (
	"time"

	"vyshbuild/internal/remote"
	"vyshbuild/internal/web"
	"vyshbuild/services/gateway/internal/adapters/clients"
	"vyshbuild/services/gateway/internal/adapters/httpapi"
	"vyshbuild/services/gateway/internal/application"
)

func main() {
	s := application.Service{
		Files:    clients.Store{Client: remote.New("store", web.Env("STORE_URL", "http://store:8080"), 4*time.Second)},
		Registry: clients.Registry{Client: remote.New("submission", web.Env("SUBMISSION_URL", "http://submission:8080"), 3*time.Second)},
		Analysis: clients.Analysis{Client: remote.New("analysis", web.Env("ANALYSIS_URL", "http://analysis:8080"), 8*time.Second)},
	}
	web.Serve(httpapi.Routes(s))
}
