package main

import (
	"go-forum/db"
	indexHandlers "go-forum/handlers"
	authHandlers "go-forum/handlers/auth"
	categoryHandler "go-forum/handlers/category"
	postHandlers "go-forum/handlers/posts"
	profileHandler "go-forum/handlers/profile"
	"go-forum/handlers/utils"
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
	//  Public Routes
	// =====================
	http.HandleFunc("/", indexHandlers.HomeHandler(dbConn))            // Homepage (view-only)
	http.HandleFunc("/login", authHandlers.LoginHandler(dbConn))       // Login page
	http.HandleFunc("/register", authHandlers.RegisterHandler(dbConn)) // Registration form
	http.HandleFunc("/favicon.ico", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})
	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	// =====================
	//  Auth-Protected Routes
	// =====================
	http.HandleFunc("/logout", utils.RequireLogin(dbConn, authHandlers.LogoutHandler(dbConn)))

	// Posts
	http.HandleFunc("/create-post", utils.RequireLogin(dbConn, postHandlers.CreatePostHandler(dbConn)))
	http.HandleFunc("/posts", utils.RequireLogin(dbConn, postHandlers.ViewPostHandler(dbConn)))
	http.HandleFunc("/post/comment", utils.RequireLogin(dbConn, postHandlers.CreateCommentHandler(dbConn)))

	// Likes/Dislikes
	http.HandleFunc("/like/post", utils.RequireLogin(dbConn, postHandlers.LikePostHandler(dbConn)))
	http.HandleFunc("/dislike/post", utils.RequireLogin(dbConn, postHandlers.DislikePostHandler(dbConn)))
	http.HandleFunc("/like/comment", utils.RequireLogin(dbConn, postHandlers.LikeCommentHandler(dbConn)))
	http.HandleFunc("/dislike/comment", utils.RequireLogin(dbConn, postHandlers.DislikeCommentHandler(dbConn)))

	// Categories (you can make this public if you want guests to view categories)
	http.HandleFunc("/category", utils.RequireLogin(dbConn, categoryHandler.ShowCategoriesHandler(dbConn)))

	// Profile
	http.HandleFunc("/profile", utils.RequireLogin(dbConn, profileHandler.ProfileHandler()))

	log.Println("🚀 Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
