package middlewares

import (
	"log/slog"
	"net/http"
	"runtime/debug"
)

// Recovery is a middleware that recovers from panics and logs the error using the provided slog.Logger instance.
func Recovery(logger *slog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
			defer func() {
				if err := recover(); err != nil {
					stack := debug.Stack()

					logger.ErrorContext(request.Context(), "panic recover",
						slog.Any("error", err),
						slog.String("stack", string(stack)),
						slog.String("path", request.URL.Path),
					)

					http.Error(writer, "Internal Server Error", http.StatusInternalServerError)
				}
			}()

			next.ServeHTTP(writer, request)
		})
	}
}
