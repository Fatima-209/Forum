package db

import (
	"database/sql"
)

// GetAllPosts fetches all posts (basic details, without categories or comments)
// TODO: Member C - Implement logic to retrieve posts with user info (JOIN user table)

func GetAllPosts(db *sql.DB) ([]Post, error) {
	rows, err := db.Query(`
	SELECT 
    p.post_id, p.user_id, u.username, p.title, p.content, p.time_created,
    COUNT(ld.like_dislike_id) FILTER (WHERE ld.is_like = 1 AND ld.comment_id IS NULL) AS likes_count
	FROM posts p
	JOIN users u ON p.user_id = u.user_id
	LEFT JOIN like_dislike ld ON p.post_id = ld.post_id
	GROUP BY p.post_id, u.username
	ORDER BY p.time_created DESC;
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post

	for rows.Next() {
		var post Post
		err := rows.Scan(
			&post.ID,
			&post.UserID,
			&post.Username,
			&post.Title,
			&post.Content,
			&post.TimeCreated,
			&post.LikesCount, // ✅ Make sure you scan it
		)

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
		JOIN users u ON p.user_id = u.user_id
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

func InsertPost(db *sql.DB, userID int, title, content string) (int, error) {
	res, err := db.Exec(`INSERT INTO posts (user_id, title, content) VALUES (?, ?, ?)`, userID, title, content)
	if err != nil {
		return 0, err
	}
	id, err := res.LastInsertId()
	return int(id), err
}

func GetPostByID(db *sql.DB, postID int) (Post, error) {
	var post Post
	const query = `
		SELECT 
			p.post_id, 
			p.user_id, 
			u.username, 
			p.title, 
			p.content, 
			p.time_created
		FROM posts p
		JOIN users u ON p.user_id = u.user_id
		WHERE p.post_id = ?
	`
	err := db.QueryRow(query, postID).
		Scan(&post.ID, &post.UserID, &post.Username, &post.Title, &post.Content, &post.TimeCreated)
	if err != nil {
		return Post{}, err
	}
	return post, nil
}
