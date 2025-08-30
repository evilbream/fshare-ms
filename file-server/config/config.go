package config

import (
	"log"
	"os"
	"strconv"
)

func GetApplicationPort() int {
	port := getEnvValue("GRPC_PORT")
	if port == "" {
		log.Fatal("GRPC_PORT environment variable is not set")
	}
	portInt, err := strconv.Atoi(port)
	if err != nil {
		log.Fatalf("Invalid GRPC_PORT value: %v", err)
	}
	return portInt

}

func getEnvValue(key string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}

	log.Fatalf("Environment variable %s not set", key)
	return ""
}
