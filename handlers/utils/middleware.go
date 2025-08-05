package utils

import (
	"context"
	"database/sql"
	"go-forum/sessions" // adjust this import path
	"net/http"
	"os"
	"path/filepath"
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

func SecureFileServer(root http.Dir) http.Handler {
	fs := http.FileServer(root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := filepath.Join(string(root), r.URL.Path)
		info, err := os.Stat(path)

		// If it's a directory, block access
		if err == nil && info.IsDir() {
			RenderError(w, http.StatusNotFound)
			return
		}

		// Otherwise serve normally
		fs.ServeHTTP(w, r)
	})
}
