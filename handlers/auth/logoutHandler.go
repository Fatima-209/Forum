package handlers

import (
	"database/sql"
	"go-forum/sessions"
	"net/http"
)

func LogoutHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Get the session cookie
		cookie, err := r.Cookie("session")
		if err != nil || cookie.Value == "" {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// Delete the session from the DB (non-fatal if it fails)
		_ = sessions.DeleteSession(db, cookie.Value)

		// Clear the cookie from the browser
		http.SetCookie(w, &http.Cookie{
			Name:     "session",
			Value:    "",
			Path:     "/",
			MaxAge:   -1, // Invalidate immediately
			HttpOnly: true,
			SameSite: http.SameSiteLaxMode,
		})

		// Redirect to login
		http.Redirect(w, r, "/login", http.StatusSeeOther)
	}
}
