// Package main
package main

import (
	"log"
	"net/http"

	"github.com/DiogenesFerminS/devboard/internal/server"
)

func main() {
	port := ":8080"
	srv := server.New(port)

	srv.RegisterRoute("GET /health", http.HandlerFunc(func(writter http.ResponseWriter, request *http.Request) {
		writter.Header().Set("Content-Type", "application/json")
		writter.WriteHeader(http.StatusOK)
		writter.Write([]byte(`{"status": "ok"}`))
	}))

	log.Println("Server running on port " + port)

	if err := srv.Start(); err != nil {
		log.Fatalf("An unexpected error has occurred %v", err)
	}

}
