package posts

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"net/http"
)

func ViewPostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.URL.Query().Get("id")
		if id == "" {
			http.Error(w, "Post ID is required", http.StatusBadRequest)
			return
		}

		post, err := db.GetPostByID(dbConn, id)
		if err != nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/posts/view.html", // or whatever the template is
		)
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Post": post,
		})
	}
}
