// posts/comment.go
package posts

import (
	"database/sql"
	"fmt"
	"go-forum/db"
	"go-forum/handlers/utils"
	"go-forum/sessions"
	"log"
	"net/http"
	"strconv"
	"time"
)

func CreateCommentHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			utils.RenderError(w, http.StatusMethodNotAllowed)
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
			utils.RenderError(w, http.StatusUnauthorized)
			return
		}

		// Step 2: Parse form values
		postIDStr := r.FormValue("post_id")
		content := r.FormValue("comment")

		postID, err := strconv.Atoi(postIDStr)
		if err != nil || content == "" {
			utils.RenderError(w, http.StatusBadRequest)
			return
		}

		// Step 3: Insert comment into database
		err = db.InsertComment(dbConn, postID, userID, content, time.Now())
		if err != nil {
			log.Println("❌ Error inserting comment:", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}

		// Step 4: Redirect back to post page
		http.Redirect(w, r, fmt.Sprintf("/posts?id=%d", postID), http.StatusSeeOther)
	}
}
