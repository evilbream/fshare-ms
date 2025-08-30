package main

import (
	"fileserver/config"
	"fileserver/envloader"
	"fileserver/internal/adapters/grpc"
	"fileserver/internal/application/core/api"
	"log"
)

func main() {
	if err := envloader.LoadEnv(".env"); err != nil { // Load environment variables from .env file
		log.Printf("Error loading environment variables: %v", err)
	}
	application := api.NewApplication()
	grpcAdapter := grpc.NewAdapter(application, config.GetApplicationPort())
	grpcAdapter.Run()
}
