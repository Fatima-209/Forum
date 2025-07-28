package db

import (
	"database/sql"
)

// GetAllPosts fetches all posts (basic details, without categories or comments)
// TODO: Member C - Implement logic to retrieve posts with user info (JOIN user table)
func GetAllPosts(db *sql.DB) ([]Post, error) {
	// Member C
	return nil, nil
}

// GetPostWithDetails fetches a single post with user, category, and comments
// TODO: Member C - Implement complex join to return full post detail
func GetPostWithDetails(db *sql.DB, postID int) (*Post, error) {
	// Member C
	return nil, nil
}
