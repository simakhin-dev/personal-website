package middleware

import (
	"crypto/subtle"
	"net/http"

	"github.com/simakhin-dev/personal-website/internal/config"
)

func Auth(next http.Handler, cfg config.AdminConfig) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		username, password, ok := r.BasicAuth()

		usernameValid := subtle.ConstantTimeCompare(
			[]byte(username),
			[]byte(cfg.Username),
		) == 1

		passwordValid := subtle.ConstantTimeCompare(
			[]byte(password),
			[]byte(cfg.Password),
		) == 1

		if !ok || !usernameValid || !passwordValid {
			w.Header().Set(
				"WWW-Authenticate",
				`Basic realm="admin"`,
			)
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
