// posts/comment.go
package posts

import (
	"database/sql"
	"fmt"
	"go-forum/db"
	"go-forum/sessions"
	"log"
	"net/http"
	"strconv"
	"time"
)

func CreateCommentHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Step 1: Session check
		var userID int
		if cookie, err := r.Cookie("session"); err == nil && cookie.Value != "" {
			if uid, err := sessions.GetUserIDBySession(dbConn, cookie.Value); err == nil {
				if user, err := db.GetUserByID(dbConn, uid); err == nil {
					userID = user.ID
				}
			}
		}
		if userID == 0 {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Step 2: Parse form values
		postIDStr := r.FormValue("post_id")
		content := r.FormValue("comment")

		postID, err := strconv.Atoi(postIDStr)
		if err != nil || content == "" {
			http.Error(w, "Invalid form input", http.StatusBadRequest)
			return
		}

		// Step 3: Insert comment into database
		err = db.InsertComment(dbConn, postID, userID, content, time.Now())
		if err != nil {
			log.Println("❌ Error inserting comment:", err)
			http.Error(w, "Failed to save comment", http.StatusInternalServerError)
			return
		}

		// Step 4: Redirect back to post page
		http.Redirect(w, r, fmt.Sprintf("/posts?id=%d", postID), http.StatusSeeOther)
	}
}
