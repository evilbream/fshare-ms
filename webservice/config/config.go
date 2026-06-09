package config

import (
	"shared/system"
	"strconv"

	"github.com/rs/zerolog/log"
)

type WebserverConfig struct {
	GrpcPort  int
	DbUrl     string
	ServePort string
}

func Load() WebserverConfig {
	dbUrl := system.GetEnvValue("DB_URL")
	servePort := system.GetEnvValue("BACKEND_PORT")

	grpcPort := system.GetEnvValue("SERVER_GRPC_PORT")
	grpcPortInt, err := strconv.Atoi(grpcPort)
	if err != nil {
		log.Fatal().Err(err).Msgf("Invalid SERVER_GRPC_PORT value: %v", err)
	}

	return WebserverConfig{
		GrpcPort:  grpcPortInt,
		DbUrl:     dbUrl,
		ServePort: servePort,
	}
}
