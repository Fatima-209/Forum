package db

import (
	"database/sql"
	"fmt"
)

// GetAllPosts fetches all posts (basic details, without categories or comments)
// TODO: Member C - Implement logic to retrieve posts with user info (JOIN user table)

func GetAllPosts(db *sql.DB) ([]Post, error) {
	rows, err := db.Query(`
		SELECT p.post_id, p.title, p.content , u.username
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		ORDER BY p.post_id DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.Username)
		if err != nil {
			return nil, err
		}
		posts = append(posts, post)
	}

	return posts, nil
}

// GetPostWithDetails fetches a single post with user, category, and comments
// TODO: Member C - Implement complex join to return full post detail
func GetPostWithDetails(db *sql.DB, postID int) (*Post, error) {
	// Fetch the main post data and author's username
	row := db.QueryRow(`
		SELECT p.post_id, p.user_id, u.username, p.title, p.content, p.time_created
		FROM posts p
		JOIN user u ON p.user_id = u.user_id
		WHERE p.post_id = ?
	`, postID)

	var post Post
	err := row.Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.TimeCreated)
	if err != nil {
		return nil, err
	}

	// ✅ Get categories using helper
	categories, err := GetCategoriesByPost(db, postID)
	if err != nil {
		return nil, err
	}
	post.Categories = categories

	// ✅ Get comments using helper
	comments, err := GetCommentsByPost(db, postID)
	if err != nil {
		return nil, err
	}
	post.Comments = comments

	return &post, nil
}

func InsertPost(db *sql.DB, userID int, title, content string) (string, error) {
	res, err := db.Exec(`
		INSERT INTO posts (user_id, title, content, time_created)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, userID, title, content)
	if err != nil {
		return "", err
	}

	lastID, err := res.LastInsertId()
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%d", lastID), nil
}
