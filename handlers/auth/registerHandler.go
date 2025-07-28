package handlers

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"log"
	"net/http"
	"regexp"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

var emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

func RegisterHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles(
				"templates/layouts/base.html",
				"templates/auth/register.html",
			)
			if err != nil {
				log.Println("Template parse error:", err)
				RenderError(w, http.StatusInternalServerError)
				return
			}

			data := struct {
				Title string
			}{
				Title: "Join Our Forum - Create Account",
			}

			if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
				log.Println("Template execution error:", err)
				RenderError(w, http.StatusInternalServerError)
			}
			return
		}

		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				RenderError(w, http.StatusBadRequest)
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			username := strings.TrimSpace(r.FormValue("username"))
			password := strings.TrimSpace(r.FormValue("password"))

			if email == "" || username == "" || password == "" {
				RenderError(w, http.StatusBadRequest)
				return
			}

			if !emailRegex.MatchString(email) {
				RenderError(w, http.StatusUnauthorized)
				return
			}

			if len(password) < 6 {
				RenderError(w, http.StatusBadRequest)
				return
			}

			exists, err := db.EmailExists(dbConn, email)
			if err != nil {
				RenderError(w, http.StatusInternalServerError)
				return
			}
			if exists {
				http.Error(w, "Email already registered", http.StatusConflict)
				return
			}

			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				RenderError(w, http.StatusInternalServerError)
				return
			}

			err = db.AddUser(dbConn, email, username, string(hashedPassword))
			if err != nil {
				RenderError(w, http.StatusInternalServerError)
				return
			}

			log.Printf("[✅ REGISTER] New user: %s", email)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		RenderError(w, http.StatusMethodNotAllowed)
	}
}
