package posts

import (
	"database/sql"
	"go-forum/db"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
	"strings"
)

func HomeHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ✅ Track session state
		var loggedIn bool
		var username string

		if cookie, err := r.Cookie("session"); err == nil && cookie.Value != "" {
			if userID, err := sessions.GetUserIDBySession(dbConn, cookie.Value); err == nil {
				if user, err := db.GetUserByID(dbConn, userID); err == nil {
					loggedIn = true
					username = user.Username
				}
			}
		}

		// ✅ Get all posts
		posts, err := db.GetAllPosts(dbConn)
		if err != nil {
			log.Printf("[HomeHandler] Error retrieving posts: %v", err)
			http.Error(w, "Failed to load posts", http.StatusInternalServerError)
			return
		}

		// ✅ Attach categories to each post
		for i := range posts {
			cats, err := db.GetCategoriesByPost(dbConn, posts[i].ID)
			if err != nil {
				log.Printf("[HomeHandler] Error fetching categories for post ID %d: %v", posts[i].ID, err)
				continue
			}
			posts[i].Categories = cats
		}

		for i := range posts {
			cats, err := db.GetCategoriesByPost(dbConn, posts[i].ID)
			if err != nil {
				log.Printf("❌ Error fetching categories for post ID %d: %v", posts[i].ID, err)
				continue
			}
			log.Printf("✅ Post ID %d has %d categories", posts[i].ID, len(cats))
			for _, cat := range cats {
				log.Printf("   - Category: %s (ID: %d)", cat.Name, cat.ID)
			}
			posts[i].Categories = cats
		}

		// ✅ Get all categories
		categories, err := db.GetAllCategories(dbConn)
		if err != nil {
			log.Printf("[HomeHandler] Error retrieving categories: %v", err)
			http.Error(w, "Failed to load categories", http.StatusInternalServerError)
			return
		}

		// ✅ Parse templates
		funcMap := template.FuncMap{
			"upper": strings.ToUpper,
			"add":   func(a, b int) int { return a + b },
			"truncate": func(s string, length int) string {
				if len(s) <= length {
					return s
				}
				return s[:length] + "..."
			},
		}

		tmpl, err := template.New("base.html").Funcs(funcMap).ParseFiles(
			"templates/layouts/base.html",
			"templates/index.html",
		)

		if err != nil {
			log.Printf("[HomeHandler] Template parsing error: %v", err)
			http.Error(w, "Template parsing failed", http.StatusInternalServerError)
			return
		}

		// ✅ Execute with data
		data := map[string]interface{}{
			"Title":      "Community Home",
			"Posts":      posts,
			"Categories": categories,
			"LoggedIn":   loggedIn,
			"Username":   username,
		}

		if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
			log.Printf("[HomeHandler] Template execution error: %v", err)
			http.Error(w, "Failed to render page", http.StatusInternalServerError)
		}
	}
}
