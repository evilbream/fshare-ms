package main

import (
	"net/http"
	"shared/system"
	"webservice/config"
	"webservice/internal/adapters/filedb"
	httpadapter "webservice/internal/adapters/http"
	"webservice/internal/application/core/api"

	"github.com/rs/zerolog/log"

	"github.com/gorilla/mux"
)

func main() {
	if err := system.LoadEnv(".env"); err != nil { // try load environment variables from .env file
		log.Warn().Err(err).Msg("Failed to load .env file")
	}

	sConfig := config.Load()

	serverRepo, err := filedb.NewServerRepository()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	application := api.NewApplication(serverRepo)
	serverHandler := httpadapter.NewServerHandler(application)
	r := mux.NewRouter()
	serverHandler.SetUpHandlers(r)

	log.Info().Msgf("Starting server on port %s", sConfig.ServePort)

	if err := http.ListenAndServe(":"+sConfig.ServePort, r); err != nil {
		log.Fatal().Err(err).Msg("Failed to start server")
	}

}
