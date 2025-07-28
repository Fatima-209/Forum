package main

import (
	"go-forum/db"
	handlers "go-forum/handlers/auth"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatal("Failed to initialize database:", err)
	}
	defer dbConn.Close()
	http.HandleFunc("/create-post", handlers.CreatePostFormHandler(dbConn))   // GET: Show form
	http.HandleFunc("/submit-post", handlers.CreatePostSubmitHandler(dbConn)) // POST: Submit form
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Prevent 404 in browser console for /favicon.ico
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	// Landing page page handler
	http.HandleFunc("/", handlers.LoginHandler(dbConn))

	// Authentication routes
	http.HandleFunc("/register", handlers.RegisterHandler(dbConn))
	// http.HandleFunc("/login", handlers.LoginHandler(dbConn))
	http.HandleFunc("/logout", handlers.LogoutHandler(dbConn))

	log.Println("Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
