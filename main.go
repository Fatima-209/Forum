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
	http.HandleFunc("/create-post", handlers.CreatePostFormHandler(dbConn)) // GET: Show form
	http.HandleFunc("/submit-post", handlers.CreatePostSubmitHandler(dbConn)) // POST: Submit form
    http.HandleFunc("/register", handlers.RegisterHandler(dbConn))
    log.Println("Server running at http://localhost:8080/")
    http.ListenAndServe(":8080", nil)
}
