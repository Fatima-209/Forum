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

func CreatePostHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := sessions.IsAuthenticated(dbConn, r)
		if !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		switch r.Method {
		case http.MethodGet:
			// ✅ Render the create post form with categories
			categories, err := db.GetAllCategories(dbConn)
			if err != nil {
				http.Error(w, "Failed to load categories", http.StatusInternalServerError)
				return
			}

			tmpl, err := template.ParseFiles(
				"templates/layouts/base.html",
				"templates/posts/create.html",
			)
			if err != nil {
				log.Printf("Template parsing error: %v", err)
				http.Error(w, "Template parsing failed", http.StatusInternalServerError)
				return
			}

			err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
				"Title":      "Create New Post",
				"Categories": categories,
			})
			if err != nil {
				log.Printf("Template execution error: %v", err)
				http.Error(w, "Template execution failed", http.StatusInternalServerError)
			}

		case http.MethodPost:
			// ✅ Handle form submission
			if err := r.ParseForm(); err != nil {
				http.Error(w, "Invalid form data", http.StatusBadRequest)
				return
			}

			title := strings.TrimSpace(r.FormValue("title"))
			content := strings.TrimSpace(r.FormValue("content"))
			categoryIDs := r.Form["categories"] // list of selected category IDs

			if title == "" || content == "" {
				http.Error(w, "Title and content cannot be empty", http.StatusBadRequest)
				return
			}

			// ✅ Insert the post and get post ID
			postID, err := db.InsertPost(dbConn, userID, title, content)
			if err != nil {
				http.Error(w, "Failed to create post", http.StatusInternalServerError)
				return
			}

			// ✅ Link each selected category
			for _, cidStr := range categoryIDs {
				cid, err := strconv.Atoi(cidStr)
				if err != nil {
					log.Printf("❌ Invalid category ID: %s", cidStr)
					continue
				}
				err = db.LinkCategoryToPost(dbConn, postID, cid)
				if err != nil {
					log.Printf("❌ Failed to link category %d to post %d: %v", cid, postID, err)
				} else {
					log.Printf("✅ Linked category %d to post %d", cid, postID)
				}
			}

			// ✅ Redirect after success
			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		}
	}
}
