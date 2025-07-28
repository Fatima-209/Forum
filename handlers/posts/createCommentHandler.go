package posts

import (
	"database/sql"
	"net/http"
)

// TODO(Member C): Handle adding a new comment to a post.
func CreateCommentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO(Member C): Parse comment input from form
		// TODO(Member C): Validate user session
		// TODO(Member C): Save comment in DB with timestamp
		// TODO(Member C): Redirect back to post detail view
	}
}
