package handlers

import (
	"database/sql"
	"go-forum/db"
	"html/template"
	"log"
	"net/http"
)

// w sends back to the browser
// r contains information about the upcoming request
func RegisterHandler(dbConn *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {	if r.Method == http.MethodGet {
		temp, err := template.ParseFiles("templates\register.html")
		if err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		temp.Execute(w, nil)
		return
	}
	if r.Method == http.MethodPost {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "Bad Request", http.StatusBadRequest)
			return
		}
		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")
		log.Printf("Received registration: email=%s, username=%s", email, username)
		err := db.AddUser(dbConn, email, username, password)
            if err != nil {
                http.Error(w, "Could not register user", http.StatusInternalServerError)
                return
            }
            log.Printf("Received registration: email=%s, username=%s", email, username)
            http.Redirect(w, r, "/login", http.StatusSeeOther)
            return
        }
        // Handle other methods (optional)
        http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
    }
	
}
