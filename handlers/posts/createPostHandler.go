package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"html/template"
	"net/http"
	"strings"
)

func CreatePostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			// Show form
			tmpl, err := template.ParseFiles(
				"templates/layouts/base.html",
				"templates/posts/create.html",
			)
			if err != nil {
				http.Error(w, "Internal Server Error", http.StatusInternalServerError)
				return
			}

			tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
				"Title":  "Create New Post",
				"UserID": userID,
			})

		case http.MethodPost:
			// Handle submission
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid form data", http.StatusBadRequest)
				return
			}

			title := strings.TrimSpace(r.FormValue("title"))
			content := strings.TrimSpace(r.FormValue("content"))

			if title == "" || content == "" {
				http.Error(w, "Title and content cannot be empty", http.StatusBadRequest)
				return
			}

			// ✅ Insert post in database
			_, err := db.InsertPost(dbConn, userID, title, content)
			if err != nil {
				http.Error(w, "Failed to create post", http.StatusInternalServerError)
				return
			}

			// ✅ Redirect to homepage
			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}
