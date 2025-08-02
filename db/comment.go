package db

import "database/sql"

// GetCommentsByPost returns comments for a specific post with user info
// TODO: Member C - Implement comment query with JOIN user table
func GetCommentsByPost(db *sql.DB, postID int) ([]Comment, error) {
	rows, err := db.Query(`
		SELECT c.comment_id, c.post_id, c.content, c.user_id, c.time, u.username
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
		var comment Comment
		var username string // not stored but can be printed/logged if needed

		err := rows.Scan(&comment.ID, &comment.PostID, &comment.Content, &comment.UserID, &comment.Time, &username)
		if err != nil {
			return nil, err
		}

		comments = append(comments, comment)
	}
	return comments, nil
}

func InsertComment(db *sql.DB, postID, userID int, content string) error {
	_, err := db.Exec(`
		INSERT INTO comments (post_id, user_id, content, time_created)
		VALUES (?, ?, ?, CURRENT_TIMESTAMP)
	`, postID, userID, content)
	return err
}
