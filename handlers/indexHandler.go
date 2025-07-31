package posts

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"log"
	"net/http"
)

func HomeHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ✅ Get all posts with user info
		posts, err := db.GetAllPosts(dbConn)
		if err != nil {
			log.Printf("Error retrieving posts: %v", err)
			http.Error(w, "Failed to load posts", http.StatusInternalServerError)
			return
		}

		// ✅ Get all categories for sidebar/filter
		categories, err := db.GetAllCategories(dbConn)
		if err != nil {
			log.Printf("Error retrieving categories: %v", err)
			http.Error(w, "Failed to load categories", http.StatusInternalServerError)
			return
		}

		// ✅ Render template
		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/index.html",
		)
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title":      "Community Home",
			"Posts":      posts,
			"Categories": categories,
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}
