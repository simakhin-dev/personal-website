package middleware

import (
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/simakhin-dev/personal-website/pkg/response"
)

func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				slog.Error(
					"panic",
					slog.String("path", r.URL.Path),
					slog.Any("error", err),
					slog.Any("stack", string(debug.Stack())),
				)

				response.JSON(w, http.StatusInternalServerError, response.Response{
					Message: "Internal server error. Try again later",
				})
			}
		}()

		next.ServeHTTP(w, r)
	})
}
