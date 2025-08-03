package handlers

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"log"
	"net/http"
)

// ShowCategoriesHandler handles the request to display all categories
func ShowCategoriesHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Fetch categories
		categories, err := db.GetAllCategories(dbConn)
		if err != nil {
			log.Printf("Error fetching categories: %v", err)
			http.Error(w, "Unable to fetch categories", http.StatusInternalServerError)
			return
		}

		// Load templates
		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/category/category.html",
		)
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// Render template
		err = tmpl.ExecuteTemplate(w, "base", map[string]any{
			"Title":      "Browse Categories",
			"Categories": categories,
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}
