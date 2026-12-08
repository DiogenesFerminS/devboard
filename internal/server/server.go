// Package server provides a simple HTTP server implementation with configurable timeouts and route registration.
package server

import (
	"net/http"
	"time"
)

// Server represents an HTTP server with a multiplexer for handling routes.
type Server struct {
	httpServer *http.Server
	mux        *http.ServeMux
}

// New creates a new instance of Server with the specified address and default timeouts.
func New(addr string) *Server {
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
	}
}

// Start begins listening for incoming HTTP requests on the configured address.
func (server *Server) Start() error {
	return server.httpServer.ListenAndServe()
}

// RegisterRoute registers a new route pattern with the specified handler in the server's multiplexer.
func (server *Server) RegisterRoute(pattern string, handler http.Handler) {
	server.mux.Handle(pattern, handler)
}

// ServeHttp serves HTTP requests using the server's multiplexer, allowing for custom handling of incoming requests.
func (server *Server) ServeHttp(writter http.ResponseWriter, request *http.Request) {
	server.mux.ServeHTTP(writter, request)
}

func (server *Server) Use(middleware func(http.Handler) http.Handler) {
	server.httpServer.Handler = middleware(server.httpServer.Handler)
}
