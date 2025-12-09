package main

import (
	"log"
	"net/http"

	"github.com/Brownie44l1/task-manager/config"
	"github.com/Brownie44l1/task-manager/internal/api"
	"github.com/Brownie44l1/task-manager/internal/repo"
	"github.com/Brownie44l1/task-manager/internal/service"
)

func main() {
	cfg := config.Load()
	log.Printf("Starting server with %s storage...", cfg.StorageType)

    // Initialize repository based on config
    repository, err := repo.NewRepository(cfg)
    if err != nil {
        log.Fatalf("Failed to initialize repository: %v", err)
    }
	
	// Create service with the repository
	svc := service.NewService(repository)
	
	// Create handler with the service
	handler := api.NewHandler(svc)
	
	// Setup routes
	routes := api.SetupRoutes(handler)
	
	// Start server
	port := ":8080"
	log.Printf("Server starting on port %s", port)
	log.Fatal(http.ListenAndServe(port, routes))
}