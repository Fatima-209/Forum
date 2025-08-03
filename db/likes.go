package db

import (
	"database/sql"
	"errors"
)

func LikeComment(db *sql.DB, userID, commentID int) error {
	return upsertLikeDislike(db, userID, 0, commentID, true)
}

func DislikeComment(db *sql.DB, userID, commentID int) error {
	return upsertLikeDislike(db, userID, 0, commentID, false)
}

func GetCommentLikesDislikes(db *sql.DB, commentID int) (likes int, dislikes int, err error) {
	row := db.QueryRow(`
        SELECT
            SUM(CASE WHEN is_like = 1 THEN 1 ELSE 0 END) AS likes,
            SUM(CASE WHEN is_like = 0 THEN 1 ELSE 0 END) AS dislikes
        FROM like_dislike
        WHERE comment_id = ? AND post_id IS NULL
    `, commentID)

	err = row.Scan(&likes, &dislikes)
	return
}

func LikePost(db *sql.DB, userID, postID int) error {
	return upsertLikeDislike(db, userID, postID, 0, true)
}

func DislikePost(db *sql.DB, userID, postID int) error {
	return upsertLikeDislike(db, userID, postID, 0, false)
}

func GetPostLikesDislikes(db *sql.DB, postID int) (likes int, dislikes int, err error) {
	row := db.QueryRow(`
        SELECT
            SUM(CASE WHEN is_like = 1 THEN 1 ELSE 0 END) AS likes,
            SUM(CASE WHEN is_like = 0 THEN 1 ELSE 0 END) AS dislikes
        FROM like_dislike
        WHERE post_id = ? AND comment_id IS NULL
    `, postID)

	err = row.Scan(&likes, &dislikes)
	return
}

func upsertLikeDislike(db *sql.DB, userID, postID, commentID int, isLike bool) error {
	if (postID == 0 && commentID == 0) || (postID != 0 && commentID != 0) {
		return errors.New("must provide exactly one of postID or commentID")
	}

	// Check if a reaction already exists
	var exists bool
	err := db.QueryRow(`
		SELECT EXISTS(
			SELECT 1 FROM like_dislike
			WHERE user_id = ? AND post_id IS ? AND comment_id IS ?
		)
	`, userID, nullableInt(postID), nullableInt(commentID)).Scan(&exists)
	if err != nil {
		return err
	}

	if exists {
		// Update the existing reaction
		_, err = db.Exec(`
			UPDATE like_dislike
			SET is_like = ?
			WHERE user_id = ? AND post_id IS ? AND comment_id IS ?
		`, isLike, userID, nullableInt(postID), nullableInt(commentID))
	} else {
		// Insert new reaction
		_, err = db.Exec(`
			INSERT INTO like_dislike (user_id, post_id, comment_id, is_like)
			VALUES (?, ?, ?, ?)
		`, userID, nullableInt(postID), nullableInt(commentID), isLike)
	}

	return err
}

func nullableInt(i int) interface{} {
	if i == 0 {
		return nil
	}
	return i
}

// Returns: (true, nil) if liked, (false, nil) if disliked, (false, sql.ErrNoRows) if no reaction
func GetUserReactionForPost(db *sql.DB, userID, postID int) (bool, error) {
	var isLike bool
	err := db.QueryRow(`
		SELECT is_like FROM like_dislike
		WHERE user_id = ? AND post_id = ? AND comment_id IS NULL
	`, userID, postID).Scan(&isLike)
	return isLike, err
}

func GetUserReactionForComment(db *sql.DB, userID, commentID int) (bool, error) {
	var isLike bool
	err := db.QueryRow(`
		SELECT is_like FROM like_dislike
		WHERE user_id = ? AND comment_id = ? AND post_id IS NULL
	`, userID, commentID).Scan(&isLike)
	return isLike, err
}
