package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
	"strings"
)

// Show form to create a new post
func CreatePostFormHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// ✅ Check session
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/posts/create.html",
		)
		if err != nil {
			log.Printf("Template parse error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title":  "Create New Post",
			"UserID": userID,
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		}
	}
}

// Handle post submission
func CreatePostSubmitHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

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

		postID, err := db.InsertPost(dbConn, userID, title, content)
		if err != nil {
			log.Printf("Failed to insert post: %v", err)
			http.Error(w, "Failed to create post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/post?id="+postID, http.StatusSeeOther)
	}
}
