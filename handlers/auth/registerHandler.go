package handlers

import (
	"database/sql"
	"go-forum/db"
	"go-forum/handlers/utils"
	"html/template"
	"log"
	"net/http"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func RegisterHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			tmpl, err := template.ParseFiles(
				"templates/layouts/base.html",
				"templates/auth/register.html",
			)
			if err != nil {
				log.Println("Template parse error:", err)
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}

			// Check for error from query string
			errorParam := r.URL.Query().Get("error")
			var errorMsg string

			switch errorParam {
			case "exists":
				errorMsg = "This email is already registered. Try logging in instead."
			case "invalid":
				errorMsg = "Something went wrong. Please try again."
			case "shortpass":
				errorMsg = "Password must be at least 6 characters long."
			case "email":
				errorMsg = "Please enter a valid email address."
			case "mismatch":
				errorMsg = "Passwords do not match. Please double-check and try again."
			case "empty":
				errorMsg = "Please fill in all required fields."
			}

			data := struct {
				Title     string
				ErrorText string
			}{
				Title:     "Join Our Forum - Create Account",
				ErrorText: errorMsg,
			}

			if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
				log.Println("Template execution error:", err)
				utils.RenderError(w, http.StatusInternalServerError)
			}
			return
		}

		if r.Method == http.MethodPost {
			if err := r.ParseForm(); err != nil {
				http.Redirect(w, r, "/register?error=invalid", http.StatusSeeOther)
				return
			}

			email := strings.TrimSpace(r.FormValue("email"))
			username := strings.TrimSpace(r.FormValue("username"))
			password := strings.TrimSpace(r.FormValue("password"))
			confirmPassword := strings.TrimSpace(r.FormValue("confirm_password"))

			valid, msg := utils.ValidateUserInput(username, email)
			if !valid {
				http.Error(w, msg, http.StatusBadRequest)
				return
			}

			if email == "" || username == "" || password == "" {
				http.Redirect(w, r, "/register?error=empty", http.StatusSeeOther)
				return
			}

			if !utils.EmailRegex.MatchString(email) {
				http.Redirect(w, r, "/register?error=email", http.StatusSeeOther)
				return
			}

			if len(password) < 6 {
				http.Redirect(w, r, "/register?error=shortpass", http.StatusSeeOther)
				return
			}

			exists, err := db.EmailExists(dbConn, email)
			if err != nil {
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}
			if exists {
				http.Redirect(w, r, "/register?error=exists", http.StatusSeeOther)
				return
			}

			if err := db.ConfirmPasswordMatch(password, confirmPassword); err != nil {
				http.Redirect(w, r, "/register?error="+err.Error(), http.StatusSeeOther)
				return
			}

			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}

			err = db.AddUser(dbConn, email, username, string(hashedPassword))
			if err != nil {
				utils.RenderError(w, http.StatusInternalServerError)
				return
			}

			log.Printf("[✅ REGISTER] New user: %s", email)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		utils.RenderError(w, http.StatusMethodNotAllowed)
	}
}
