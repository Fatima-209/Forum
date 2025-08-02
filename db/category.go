package db

import "database/sql"

// GetAllCategories returns all available categories
// TODO: Member C - Implement SELECT * FROM category
func GetAllCategories(db *sql.DB) ([]Category, error) {
	rows, err := db.Query(`
		SELECT c.id, c.name, COUNT(cp.post_id) as post_count
		FROM categories c
		LEFT JOIN category_post cp ON c.id = cp.category_id
		GROUP BY c.id, c.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		err := rows.Scan(&c.ID, &c.Name, &c.PostCount) // Make sure PostCount is scanned
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// GetCategoriesByPost returns all categories associated with a post
// TODO: Member C - Implement JOIN between category_post and category
func GetCategoriesByPost(db *sql.DB, postID int) ([]Category, error) {
	rows, err := db.Query(`
		SELECT c.category_id, c.category_name
		FROM category_post cp
		JOIN category c ON cp.category_id = c.category_id
		WHERE cp.post_id = ?
	`, postID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []Category
	for rows.Next() {
		var c Category
		err := rows.Scan(&c.ID, &c.Name)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}
