package handlers

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"log"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// w sends back to the browser
// r contains information about the upcoming request
func RegisterHandler(dbConn *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			temp, err := template.ParseFiles("templates\register.html")
			if err != nil {
				http.Error(w, "Bad Request", http.StatusBadRequest)
				return
			}
			temp.Execute(w, nil)
			return
		}
		if r.Method == http.MethodPost {
			err := r.ParseForm()
			if err != nil {
				http.Error(w, "Bad Request", http.StatusBadRequest)
				return
			}

			email := r.FormValue("email")
			username := r.FormValue("username")
			password := r.FormValue("password")

			// Check if email already exists
			exists, err := db.EmailExists(dbConn, email)
			if err != nil {
				http.Error(w, "Server Error", http.StatusInternalServerError)
				return
			}
			if exists {
				http.Error(w, "Email already registered", http.StatusConflict)
				return
			}

			// Hash the password using bcrypt
			hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
			if err != nil {
				http.Error(w, "Could not hash password", http.StatusInternalServerError)
				return
			}

			// Save user to DB
			err = db.AddUser(dbConn, email, username, string(hashedPassword))
			if err != nil {
				http.Error(w, "Could not register user", http.StatusInternalServerError)
				return
			}

			log.Printf("User registered: %s", email)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
	}
}
