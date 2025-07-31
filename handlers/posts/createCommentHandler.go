package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func CreateCommentHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
			return
		}

		// ✅ Parse and validate form values
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Invalid form data", http.StatusBadRequest)
			return
		}

		commentText := strings.TrimSpace(r.FormValue("comment"))
		postIDStr := r.FormValue("post_id")

		if commentText == "" || postIDStr == "" {
			http.Error(w, "Missing comment or post ID", http.StatusBadRequest)
			return
		}

		postID, err := strconv.Atoi(postIDStr)
		if err != nil {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		// ✅ Check session
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		// ✅ Save comment to DB
		err = db.InsertComment(dbConn, postID, userID, commentText)
		if err != nil {
			log.Printf("Failed to insert comment: %v", err)
			http.Error(w, "Failed to save comment", http.StatusInternalServerError)
			return
		}

		// ✅ Redirect back to post view
		http.Redirect(w, r, "/post?id="+strconv.Itoa(postID), http.StatusSeeOther)
	}
}
