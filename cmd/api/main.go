// Package main
package main

import (
	"log"

	"github.com/DiogenesFerminS/devboard/internal/handler"
	"github.com/DiogenesFerminS/devboard/internal/server"
)

func main() {
	port := ":8080"
	srv := server.New(port)

	healthHandler := handler.NewHealthHandler()

	srv.RegisterRoute("GET /health", healthHandler)

	log.Println("Server running on port " + port)

	if err := srv.Start(); err != nil {
		log.Fatalf("An unexpected error has occurred %v", err)
	}

}
