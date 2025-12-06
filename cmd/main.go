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
	
	// Get the database connection from config
	db := cfg.GetDB()
	defer db.Close()
	
	// Create repository with the database connection
	repository := repo.NewRepo(db)
	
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