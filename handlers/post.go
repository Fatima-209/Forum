package handlers

import (
	"database/sql"
	"html/template"
	"net/http"
)



func CreatePostSubmitHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Basic form parsing
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Form Parse Error", http.StatusBadRequest)
			return
		}

		title := r.FormValue("title")
		content := r.FormValue("content")
		categoryIDs := r.Form["categories"] // from <select multiple>

		// TODO: replace with session user ID once session implemented
		userID := 1 // placeholder

		tx, err := db.Begin()
		if err != nil {
			http.Error(w, "DB Error", http.StatusInternalServerError)
			return
		}

		// Insert post
		res, err := tx.Exec(`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`, userID, title, content)
		if err != nil {
			tx.Rollback()
			http.Error(w, "Insert Error", http.StatusInternalServerError)
			return
		}

		postID, _ := res.LastInsertId()

		// Link to categories
		for _, catID := range categoryIDs {
			_, err := tx.Exec(`INSERT INTO post_categories (post_id, category_id) VALUES (?, ?)`, postID, catID)
			if err != nil {
				tx.Rollback()
				http.Error(w, "Category Link Error", http.StatusInternalServerError)
				return
			}
		}

		tx.Commit()
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}



func CreatePostFormHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Ensure method is GET
		if r.Method != http.MethodGet {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// Render the create post form
		tmpl, err := template.ParseFiles("templates/create_post.html")
		if err != nil {
			http.Error(w, "Template Error", http.StatusInternalServerError)
			return
		}
		tmpl.Execute(w, nil)
	}
}
