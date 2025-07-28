package posts

import (
	"database/sql"
	"net/http"
)

// TODO(Member C): Display homepage with a list of all or most recent posts.
func HomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// TODO(Member C): Retrieve recent posts from DB
		// TODO(Member C): Load categories for filters
		// TODO(Member C): Render home template with posts and categories
	}
}
