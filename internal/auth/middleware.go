package auth

import (
	"log"
	"net/http"
	"strconv"
)

func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("token")
		if err != nil {
			log.Printf("[AUTH] No token cookie, redirecting to /login (path: %s)", r.URL.Path)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		claims, err := ValidateToken(cookie.Value)
		if err != nil {
			log.Printf("[AUTH] Invalid token: %v, redirecting to /login (path: %s)", err, r.URL.Path)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Логируем успешную аутентификацию
		log.Printf("[AUTH] User authenticated: ID=%d, Username=%s, Role=%s, Path=%s",
			claims.ID, claims.Username, claims.Role, r.URL.Path)

		r.Header.Set("X-User-ID", strconv.Itoa(claims.ID))
		r.Header.Set("X-Username", claims.Username)
		r.Header.Set("X-Role", claims.Role)

		next(w, r)
	}
}

func AdminMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		role := r.Header.Get("X-Role")
		if role != "admin" {
			log.Printf("[ADMIN] Access denied: role=%s, path=%s", role, r.URL.Path)
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}
		next(w, r)
	}
}
