package handlers

import (
	"database/sql"
	"go-forum/db"
	"go-forum/handlers/utils"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
	"strconv"
	"strings"
)

// ShowPostsByCategoryHandler shows posts under a specific category
func ShowPostsByCategoryHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// ✅ Session state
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

		// ✅ Parse category ID from URL path
		categoryIDStr := r.URL.Path[len("/category/"):]
		categoryID, err := strconv.Atoi(categoryIDStr)
		if err != nil {
			utils.RenderError(w, http.StatusNotFound)
			return
		}

		// ✅ Fetch category details
		category, err := db.GetCategoryByID(dbConn, categoryID)
		if err != nil || category == nil {
			log.Printf("Error fetching category: %v", err)
			utils.RenderError(w, http.StatusNotFound)
			return
		}

		// ✅ Fetch posts under this category
		posts, err := db.GetPostsByCategory(dbConn, categoryID)
		if err != nil {
			log.Printf("Error fetching posts for category %d: %v", categoryID, err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}

		// ✅ Attach categories to each post
		for i := range posts {
			categories, err := db.GetCategoriesByPost(dbConn, posts[i].ID)
			if err != nil {
				log.Printf("Error fetching categories for post %d: %v", posts[i].ID, err)
				continue
			}
			posts[i].Categories = categories
		}

		// ✅ Template func map
		funcMap := template.FuncMap{
			"upper": strings.ToUpper,
			"add":   func(a, b int) int { return a + b },
		}

		// ✅ Parse templates
		tmpl, err := template.New("base.html").Funcs(funcMap).ParseFiles(
			"templates/layouts/base.html",
			"templates/category/view.html",
		)
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}

		// ✅ Execute with data including session info
		data := map[string]any{
			"Title":    "Posts for " + category.Name,
			"Category": category,
			"Posts":    posts,
			"LoggedIn": loggedIn,
			"Username": username,
		}

		if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
			log.Printf("Template execution error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
		}
	}
}
