// Package main
package main

import (
	"log/slog"
	"net/http"
	"os"

	"github.com/DiogenesFerminS/devboard/internal/handler"
	"github.com/DiogenesFerminS/devboard/internal/logger"
	"github.com/DiogenesFerminS/devboard/internal/middlewares"
	"github.com/DiogenesFerminS/devboard/internal/server"
)

func main() {

	// logger := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
	// 	Level: slog.LevelDebug,
	// }))

	logger := logger.New(logger.DefaultConfig())

	port := ":8080"
	srv := server.New(port, logger)

	srv.Use(middlewares.Recovery(logger))
	srv.Use(middlewares.Logger(logger))

	healthHandler := handler.NewHealthHandler()

	srv.RegisterRoute("GET /health", healthHandler)
	srv.RegisterRoute("GET /panic", http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("Simulated panic for testing recovery middleware")
	}))

	// log.Println("Server running on port " + port)

	if err := srv.Start(); err != nil {
		logger.Error("An unexpected error has occurred", slog.Any("error", err))
		os.Exit(1)
	}

}
