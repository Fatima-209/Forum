package db

import "database/sql"

// GetAllCategories returns all available categories
// TODO: Member C - Implement SELECT * FROM category
func GetAllCategories(db *sql.DB) ([]Category, error) {
	// Member C
	return nil, nil
}

// GetCategoriesByPost returns all categories associated with a post
// TODO: Member C - Implement JOIN between category_post and category
func GetCategoriesByPost(db *sql.DB, postID int) ([]Category, error) {
	// Member C
	return nil, nil
}
