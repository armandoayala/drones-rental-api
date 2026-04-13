package main

import (
	"log"

	"github.com/armlabs/drones-rental-api/internal/infrastructure"
)

func main() {
	server, err := infrastructure.InitializeServer()
	if err != nil {
		log.Fatalf("failed to initialize server: %v", err)
	}

	log.Println("ArmLabs Drones Rental API listening on :8080")
	if err := server.Run(":8080"); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
