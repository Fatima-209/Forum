package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

func ViewPostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Println("✅ ViewPostHandler triggered")

		postIDStr := r.URL.Query().Get("id")
		log.Println("🔍 postIDStr:", postIDStr)

		postID, err := strconv.Atoi(postIDStr)
		if err != nil || postIDStr == "" {
			http.Error(w, "Invalid post ID", http.StatusBadRequest)
			return
		}

		post, err := db.GetPostWithDetails(dbConn, postID)
		if err != nil {
			log.Println("❌ Error fetching post:", err)
			http.Error(w, "Post not found", http.StatusNotFound)
			return
		}

		log.Println("✅ Post loaded successfully")

		// 🔐 Check if user is logged in and get their reaction
		userID, isLoggedIn := sessions.IsAuthenticated(dbConn, r)
		userReaction := ""

		if isLoggedIn {
			reaction, err := db.GetUserReactionForPost(dbConn, userID, post.ID)
			if err == nil {
				if reaction {
					userReaction = "like"
				} else {
					userReaction = "dislike"
				}
			}
		}

		// 🔢 Fetch post like/dislike counts
		likes, dislikes, _ := db.GetPostLikesDislikes(dbConn, post.ID)

		// 📦 Format post
		postMap := map[string]interface{}{
			"ID":         post.ID,
			"UserID":     post.UserID,
			"Username":   post.Username,
			"Title":      post.Title,
			"Content":    post.Content,
			"Categories": post.Categories,
			"Time":       post.TimeCreated.Format("Jan 2, 2006"),
			"Likes":      likes,
			"Dislikes":   dislikes,
			"Reaction":   userReaction,
		}

		// 💬 Format comments with like/dislike + reaction
		var commentsList []map[string]interface{}
		for _, c := range post.Comments {
			cLikes, cDislikes, _ := db.GetCommentLikesDislikes(dbConn, c.ID)

			cMap := map[string]interface{}{
				"ID":       c.ID,
				"Username": c.Username,
				"Content":  c.Content,
				"Time":     c.Time.Format("Jan 2, 2006"),
				"Likes":    cLikes,
				"Dislikes": cDislikes,
			}

			if isLoggedIn {
				cReact, err := db.GetUserReactionForComment(dbConn, userID, c.ID)
				if err == nil {
					if cReact {
						cMap["Reaction"] = "like"
					} else {
						cMap["Reaction"] = "dislike"
					}
				}
			}

			commentsList = append(commentsList, cMap)
		}

		// 🛠 Template Funcs
		funcMap := template.FuncMap{
			"upper": strings.ToUpper,
		}

		tmpl, err := template.New("base").Funcs(funcMap).ParseFiles(
			"templates/layouts/base.html",
			"templates/posts/detail.html",
		)
		if err != nil {
			log.Println("❌ Template parsing error:", err)
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		defer func() {
			if r := recover(); r != nil {
				log.Printf("🔥 Template panic: %v", r)
				http.Error(w, "Template crash", http.StatusInternalServerError)
			}
		}()

		err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Post":     postMap,
			"Comments": commentsList,
		})
		if err != nil {
			log.Println("❌ Template execution error:", err)
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
			return
		}
	}
}
