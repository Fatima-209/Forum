package db

import "time"

type User struct {
	ID           int
	Email        string
	Username     string
	PasswordHash string
}

type Post struct {
	ID          int
	UserID      int
	Username 	string
	Title       string
	Content     string
	Categories []Category
	Comments []Comment
	TimeCreated time.Time
}

type Comment struct {
	ID      int
	PostID  int
	Content string
	UserID  int
	Time    time.Time
}

type Category struct {
	ID   int
	Name string
}

type CategoryPost struct {
	CategoryID int
	PostID     int
}

type LikeDislike struct {
	ID        int
	IsLike    bool // true for like, false for dislike
	PostID    *int // nullable
	UserID    int
	CommentID *int // nullable
}
