// Package server provides a simple HTTP server implementation with configurable timeouts and route registration.
package server

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

// Server represents an HTTP server with a multiplexer for handling routes.
type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
	logger     *slog.Logger
}

// New creates a new instance of Server with the specified address and default timeouts.
func New(addr string, logger *slog.Logger) *Server {
	mux := http.NewServeMux()

	httpServer := &http.Server{
		Addr:    addr,
		Handler: mux,

		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return &Server{
		httpServer: httpServer,
		mux:        mux,
		logger:     logger,
	}
}

// Start begins listening for incoming HTTP requests on the configured address.
func (server *Server) Start() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGTERM, syscall.SIGINT)

	defer signal.Stop(quit)

	serveErr := make(chan error, 1)

	go func() {
		server.logger.Info("Server running on port:", slog.String("Addr", server.httpServer.Addr))
		if err := server.httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			serveErr <- err
		}
	}()

	select {
	case err := <-serveErr:
		return err
	case sig := <-quit:
		server.logger.Info("Signal Received, starting shutdown",
			slog.String("signal", sig.String()))
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.httpServer.Shutdown(ctx); err != nil {
		server.logger.Error("Error en shutdown", slog.Any("error", err))
		return err
	}

	server.logger.Info("Server stopped successfully")
	return nil
}

// RegisterRoute registers a new route pattern with the specified handler in the server's multiplexer.
func (server *Server) RegisterRoute(pattern string, handler http.Handler) {
	server.mux.Handle(pattern, handler)
}

// ServeHTTP serves HTTP requests using the server's multiplexer, allowing for custom handling of incoming requests.
func (server *Server) ServeHTTP(writter http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writter, request)
}

// Use applies the provided middleware function to the server's HTTP handler, allowing for request processing and logging before reaching the registered routes.
func (server *Server) Use(middleware func(http.Handler) http.Handler) {
	server.httpServer.Handler = middleware(server.httpServer.Handler)
}
