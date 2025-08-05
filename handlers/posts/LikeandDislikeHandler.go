package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/handlers/utils"
	"go-forum/sessions"
	"log"
	"net/http"
	"strconv"
)

func LikePostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		postID, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := db.LikePost(dbConn, userID, postID); err != nil {
			log.Printf("[LikePostHandler] Error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
	}
}

func DislikePostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		postID, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := db.DislikePost(dbConn, userID, postID); err != nil {
			log.Printf("[DislikePostHandler] Error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
	}
}

func LikeCommentHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		commentID, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := db.LikeComment(dbConn, userID, commentID); err != nil {
			log.Printf("[LikeCommentHandler] Error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
	}
}

func DislikeCommentHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		commentID, _ := strconv.Atoi(r.URL.Query().Get("id"))
		if err := db.DislikeComment(dbConn, userID, commentID); err != nil {
			log.Printf("[DislikeCommentHandler] Error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, r.Referer(), http.StatusSeeOther)
	}
}
