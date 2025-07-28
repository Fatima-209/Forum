package handlers

import (
	"database/sql"
	"go-forum/db"
	"go-forum/handlers/utils"
	"go-forum/sessions"
	"html/template"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func LoginHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {

		case http.MethodGet:
			tmpl, err := template.ParseFiles(
				"templates/layouts/base.html",
				"templates/auth/login.html",
			)
			if err != nil {
				log.Printf("Template parse error: %v", err)
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}

			err = tmpl.ExecuteTemplate(w, "base", map[string]interface{}{
				"Title": "Login",
			})
			if err != nil {
				log.Printf("Template execution error: %v", err)
				utils.RenderError(w, http.StatusInternalServerError)
			}
			return

		case http.MethodPost:
			if err := r.ParseForm(); err != nil {
				log.Printf("Form parse error: %v", err)
				utils.RenderError(w, http.StatusBadRequest)
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			password := strings.TrimSpace(r.FormValue("password"))

			if email == "" || password == "" {
				utils.RenderError(w, http.StatusUnauthorized)
				return
			}

			if !utils.EmailRegex.MatchString(email) {
				utils.RenderError(w, http.StatusUnauthorized)
				return
			}

			user, err := db.GetUserByEmail(dbConn, email)
			if err != nil {
				log.Printf("User not found: %s - %v", email, err)
				utils.RenderError(w, http.StatusUnauthorized)
				return
			}

			if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
				log.Printf("Invalid password for user: %s", email)
				utils.RenderError(w, http.StatusUnauthorized)
				return
			}

			sessionID, err := sessions.CreateSession(dbConn, user.ID)
			if err != nil {
				log.Printf("Session creation failed for user: %s - %v", email, err)
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}

			http.SetCookie(w, &http.Cookie{
				Name:     "session",
				Value:    sessionID,
				Path:     "/",
				HttpOnly: true,
				MaxAge:   86400, // 1 day
				SameSite: http.SameSiteLaxMode,
			})

			log.Printf("[✅ LOGIN] User logged in: %s", email)
			http.Redirect(w, r, "/", http.StatusSeeOther)

		default:
			utils.RenderError(w, http.StatusMethodNotAllowed)
		}
	}
}
