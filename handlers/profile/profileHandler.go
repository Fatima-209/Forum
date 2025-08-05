package handlers

import (
	"go-forum/handlers/utils"
	"html/template"
	"log"
	"net/http"
)

// ProfileHandler serves the user profile page.
func ProfileHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles(
			"templates/layouts/base.html",
			"templates/auth/profile.html",
		)
		if err != nil {
			log.Printf("Template parsing error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
			return
		}

		err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
			"Title": "My Profile",
			// TODO: Add real user data once session/user system is integrated
		})
		if err != nil {
			log.Printf("Template execution error: %v", err)
			utils.RenderError(w, http.StatusInternalServerError)
		}
	}
}
