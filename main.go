package main

import (
	"go-forum/db"
	indexHandlers "go-forum/handlers"
	authHandlers "go-forum/handlers/auth"
	categoryHandler "go-forum/handlers/category"
	postHandlers "go-forum/handlers/posts"
	profileHandler "go-forum/handlers/profile"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Initialize DB connection
	dbConn, err := db.InitDB()
	if err != nil {
		log.Fatal("❌ Failed to initialize database:", err)
	}
	defer dbConn.Close()

	// =====================
	//  Auth Routes
	// =====================
	http.HandleFunc("/login", authHandlers.LoginHandler(dbConn))       // Login page
	http.HandleFunc("/register", authHandlers.RegisterHandler(dbConn)) // Registration form
	http.HandleFunc("/logout", authHandlers.LogoutHandler(dbConn))     // Logout handler

	// =====================
	//  Post Creation
	// =====================
	http.HandleFunc("/create-post", postHandlers.CreatePostHandler(dbConn))

	// =====================
	//  Browse Categories
	// =====================
	http.HandleFunc("/category", categoryHandler.ShowCategoriesHandler(dbConn)) // Show all categories

	// =====================
	//  Profile & User Info
	// =====================
	http.HandleFunc("/profile", profileHandler.ProfileHandler()) // User profile page

	// =====================
	//  Post Viewing & Listing
	// =====================
	http.HandleFunc("/posts", postHandlers.ViewPostHandler(dbConn))
	http.HandleFunc("/post/comment", postHandlers.CreateCommentHandler(dbConn)) // POST: add comment
	http.HandleFunc("/like/post", postHandlers.LikePostHandler(dbConn))
	http.HandleFunc("/dislike/post", postHandlers.DislikePostHandler(dbConn))
	http.HandleFunc("/like/comment", postHandlers.LikeCommentHandler(dbConn))
	http.HandleFunc("/dislike/comment", postHandlers.DislikeCommentHandler(dbConn))

	// =====================
	// Static Files
	// =====================
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// Prevent 404 error for /favicon.ico
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	// =====================
	//  Home Page
	// =====================
	http.HandleFunc("/", indexHandlers.HomeHandler(dbConn)) // GET: all posts

	log.Println("🚀 Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
