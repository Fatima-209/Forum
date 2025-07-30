package handlers

import (
	"database/sql"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
)

func IndexHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var userID int
		var loggedIn bool

		// Try to get session (optional)
		cookie, err := r.Cookie("session")
		if err == nil && cookie.Value != "" {
			if uid, err := sessions.GetUserIDBySession(dbConn, cookie.Value); err == nil {
				userID = uid
				loggedIn = true
			}
		}

		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/index.html",
		)
		if err != nil {
			log.Printf("Template parse error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title":    "Home",
			"UserID":   userID,
			"LoggedIn": loggedIn,
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}
