package main

import (
	"go-forum/db"
	indexHandlers "go-forum/handlers"
	authHandlers "go-forum/handlers/auth"
	categoryHandler "go-forum/handlers/category"
	postHandlers "go-forum/handlers/posts"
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

	// Create new ServeMux
	mux := http.NewServeMux()

	// =====================
	//  Public Routes
	// =====================
	mux.HandleFunc("/", indexHandlers.HomeHandler(dbConn))            // Homepage (view-only)
	mux.HandleFunc("/login", authHandlers.LoginHandler(dbConn))       // Login page
	mux.HandleFunc("/register", authHandlers.RegisterHandler(dbConn)) // Registration form
	mux.Handle("/static/", http.StripPrefix("/static/", utils.SecureFileServer(http.Dir("static"))))

	// =====================
	//  Auth-Protected Routes
	// =====================
	mux.HandleFunc("/logout", utils.RequireLogin(dbConn, authHandlers.LogoutHandler(dbConn)))

	// Posts
	mux.HandleFunc("/create-post", utils.RequireLogin(dbConn, postHandlers.CreatePostHandler(dbConn)))
	mux.HandleFunc("/posts", utils.RequireLogin(dbConn, postHandlers.ViewPostHandler(dbConn)))
	mux.HandleFunc("/post/comment", utils.RequireLogin(dbConn, postHandlers.CreateCommentHandler(dbConn)))

	// Likes/Dislikes
	mux.HandleFunc("/like/post", utils.RequireLogin(dbConn, postHandlers.LikePostHandler(dbConn)))
	mux.HandleFunc("/dislike/post", utils.RequireLogin(dbConn, postHandlers.DislikePostHandler(dbConn)))
	mux.HandleFunc("/like/comment", utils.RequireLogin(dbConn, postHandlers.LikeCommentHandler(dbConn)))
	mux.HandleFunc("/dislike/comment", utils.RequireLogin(dbConn, postHandlers.DislikeCommentHandler(dbConn)))

	// Categories
	mux.HandleFunc("/category", utils.RequireLogin(dbConn, categoryHandler.ShowCategoriesHandler(dbConn)))
	mux.HandleFunc("/category/", utils.RequireLogin(dbConn, categoryHandler.ShowPostsByCategoryHandler(dbConn)))

	// =====================
	//  Fallback for 404
	// =====================
	wrappedMux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		handler, pattern := mux.Handler(r)
		if pattern == "" {
			utils.RenderError(w, http.StatusNotFound)
			return
		}
		handler.ServeHTTP(w, r)
	})

	log.Println("🚀 Server running at http://localhost:8080/")
	log.Fatal(http.ListenAndServe(":8080", wrappedMux))
}
