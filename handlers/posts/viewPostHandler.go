package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"net/http"
	"strconv"
	"html/template"
)

func ViewPostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// ✅ Check if user is logged in
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// ✅ Extract post ID from URL
		postIDStr := r.URL.Query().Get("id")
		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// ✅ Fetch post data, author info, categories, and comments
		post, err := db.GetPostWithDetails(dbConn, postID)
		if err != nil {
			http.Error(w, "Server error", http.StatusInternalServerError)
			return
		}
		if post == nil {
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}
		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",   // layout template
			"templates/posts/view.html", // your view post template
		)
		if err != nil {
			http.Error(w, "Error parsing templates", http.StatusInternalServerError)
			return
		}
		// ✅ Render the post details page
		data := struct {
			UserID int
			Post   *db.Post
		}{
			UserID: userID,
			Post:   post,
		}

		err = tmpl.ExecuteTemplate(w,"view.html", data)
		if err != nil {
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
	}
}
