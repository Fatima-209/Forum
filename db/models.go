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
	Username    string
	Title       string
	Content     string
	LikesCount  int
	Categories  []Category
	Comments    []Comment
	TimeCreated time.Time
	Likes       int // <-- add this
	Dislikes    int // <-- add this
}

type Comment struct {
	ID       int
	PostID   int
	Username string
	Content  string
	UserID   int
	Time     time.Time
	Likes    int // <-- add this
	Dislikes int // <-- add this
}

type Category struct {
	ID        int
	Name      string
	PostCount int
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
