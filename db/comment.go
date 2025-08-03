package db

import (
	"database/sql"
	"time"
)

func GetCommentsByPost(db *sql.DB, postID int) ([]Comment, error) {
	rows, err := db.Query(`
		SELECT c.comment_id, c.user_id, u.username, c.content, c.time
		FROM comments c
		JOIN users u ON c.user_id = u.user_id
		WHERE c.post_id = ?
		ORDER BY c.time ASC
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var comments []Comment
	for rows.Next() {
		var c Comment
		err := rows.Scan(&c.ID, &c.UserID, &c.Username, &c.Content, &c.Time)
		if err != nil {
			return nil, err
		}
		comments = append(comments, c)
	}
	return comments, nil
}

func InsertComment(db *sql.DB, postID int, userID int, content string, createdAt time.Time) error {
	_, err := db.Exec(`
		INSERT INTO comments (post_id, user_id, content, time)
		VALUES (?, ?, ?, ?)
	`, postID, userID, content, createdAt)

	return err
}
