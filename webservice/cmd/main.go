package main

import (
	"log"
	"net/http"
	"webservice/config"
	"webservice/envloader"
	"webservice/internal/adapters/db"
	httpadapter "webservice/internal/adapters/http"
	"webservice/internal/application/core/api"

	"github.com/gorilla/mux"
)

func main() {
	envloader.LoadEnv(".env") // try load environment variables from .env file
	dbAdapter, err := db.NewAdapter(config.GetDbUrl())
	if err != nil {
		panic(err)
	}
	application := api.NewApplication(dbAdapter)
	serverHandler := httpadapter.NewServerHandler(application)
	r := mux.NewRouter()
	serverHandler.SetUpHandlers(r)

	servePort := config.GetServePort()
	log.Printf("Starting server on :%s", servePort)
	if err := http.ListenAndServe(":"+servePort, r); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

}
