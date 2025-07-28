package db

import "database/sql"

// GetCommentsByPost returns comments for a specific post with user info
// TODO: Member C - Implement comment query with JOIN user table
func GetCommentsByPost(db *sql.DB, postID int) ([]Comment, error) {
	// Member C
	return nil, nil
}
