package config

import (
	"log"
	"os"
	"strconv"
)

func GetGrpcPort() int {
	port := getEnvValue("SERVER_GRPC_PORT")
	if port == "" {
		log.Fatal("SERVER_GRPC_PORT environment variable is not set")
	}
	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid SERVER_GRPC_PORT value: %v", err)
	}
	return portInt
}

func GetDbUrl() string {
	dbUrl := getEnvValue("DB_URL")
	if dbUrl == "" {
		log.Fatal("DB_URL environment variable is not set")
	}
	return dbUrl
}

func GetServePort() string {
	backendUrl := getEnvValue("BACKEND_PORT")
	if backendUrl == "" {
		log.Fatal("BACKEND_PORT environment variable is not set")
	}
	return backendUrl
}

func getEnvValue(key string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	log.Fatalf("Environment variable %s not set", key)
	return ""
}
