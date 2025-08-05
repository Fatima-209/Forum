package db

import "database/sql"

func GetCategoryByID(db *sql.DB, id int) (*Category, error) {
	var c Category
	err := db.QueryRow(`
		SELECT id, name
		FROM categories
		WHERE id = ?
	`, id).Scan(&c.ID, &c.Name)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, nil // Not found
		}
		return nil, err
	}

	return &c, nil
}

// GetAllCategories returns all available categories with post counts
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
		err := rows.Scan(&c.ID, &c.Name, &c.PostCount)
		if err != nil {
			return nil, err
		}
		categories = append(categories, c)
	}
	return categories, nil
}

// GetCategoriesByPost returns all categories associated with a specific post
func GetCategoriesByPost(db *sql.DB, postID int) ([]Category, error) {
	rows, err := db.Query(`
		SELECT c.id, c.name
		FROM category_post cp
		JOIN categories c ON cp.category_id = c.id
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

// GetPostsByCategory fetches all posts linked to a given category ID
func GetPostsByCategory(db *sql.DB, categoryID int) ([]Post, error) {
	rows, err := db.Query(`
		SELECT 
			p.post_id, p.title, p.content, p.time_created, u.username
		FROM 
			posts p
		JOIN 
			users u ON p.user_id = u.user_id
		JOIN 
			category_post cp ON p.post_id = cp.post_id
		WHERE 
			cp.category_id = ?
		ORDER BY 
			p.time_created DESC
	`, categoryID)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []Post
	for rows.Next() {
		var p Post
		err := rows.Scan(&p.ID, &p.Title, &p.Content, &p.TimeCreated, &p.Username)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}

func LinkCategoryToPost(db *sql.DB, postID, categoryID int) error {
	_, err := db.Exec(`INSERT INTO category_post (post_id, category_id) VALUES (?, ?)`, postID, categoryID)
	return err
}

// Category represents a forum category with its ID, name, and post count
