package posts

import (
	"database/sql"
	"net/http"
)

// TODO(Member C): Show post creation form & handle form submission.
func CreatePostFormHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO(Member C): Render form for creating a new post (GET)
	}
}

func CreatePostSubmitHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO(Member C): Parse form inputs (POST)
		// TODO(Member C): Validate data and user session
		// TODO(Member C): Insert post into DB and redirect to view page
	}
}
