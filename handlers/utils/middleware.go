package utils

import (
	"context"
	"database/sql"
	"go-forum/sessions" // adjust this import path
	"net/http"
)

type contextKey string

func RequireLogin(db *sql.DB, next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(db, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Store userID in request context for handler use
		ctx := context.WithValue(r.Context(), contextKey("userID"), userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	}
}
