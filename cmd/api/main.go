// Package main
package main

import (
	"log"
	"log/slog"
	"os"

	"github.com/DiogenesFerminS/devboard/internal/handler"
	"github.com/DiogenesFerminS/devboard/internal/middlewares"
	"github.com/DiogenesFerminS/devboard/internal/server"
)

func main() {

	logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))

	port := ":8080"
	srv := server.New(port)

	srv.Use(middlewares.Logger(logger))
	healthHandler := handler.NewHealthHandler()

	srv.RegisterRoute("GET /health", healthHandler)

	// log.Println("Server running on port " + port)

	logger.Info("Servidor iniciado", slog.String("addr", ":8080"))

	if err := srv.Start(); err != nil {
		log.Fatalf("An unexpected error has occurred %v", err)
	}

}
