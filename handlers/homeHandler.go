package handlers

import (
	"database/sql"
	"html/template"
	"log"
	"net/http"
)

func HomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// In future: fetch posts, categories, etc. from db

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
			"Title": "Home",
			// "Posts": posts, etc.
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}
