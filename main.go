package main

import (
	"go-forum/db"
	"go-forum/handlers"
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

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Prevent 404 in browser console for /favicon.ico
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	// Landing page page handler
	http.HandleFunc("/", handlers.IndexHandler)

	// Authentication routes
	http.HandleFunc("/register", handlers.RegisterHandler(dbConn))
	http.HandleFunc("/login", handlers.LoginHandler(dbConn))
	http.HandleFunc("/logout", handlers.LogoutHandler(dbConn))
	http.HandleFunc("/home", handlers.HomeHandler)

	log.Println("Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
