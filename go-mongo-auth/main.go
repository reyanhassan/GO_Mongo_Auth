package main

import (
	"go-mongo-auth/routes"
	"log"
)

func main() {
	// Initialize the router and start the server
	router := routes.SetupRoutes()

	// Start server on port 8090 (changed to avoid conflicts)
	log.Println("Server starting on http://localhost:8090")
	if err := router.Run(":8090"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
