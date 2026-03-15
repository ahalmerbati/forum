package database

import (
	"fmt"
	"forum/internal/models"
)

// CreatePostCategory links a specific post to a category in the junction table
func (db *Database) CreatePostCategory(postID, categoryID int) error {
	_, err := db.Connection.Exec(`INSERT INTO post_categories(post_id, category_id) VALUES(?,?)`, postID, categoryID)
	if err != nil {
		return fmt.Errorf("server error: %v", err)
	}
	return nil
}

// GetPostCategory retrieves all categories associated with a specific post ID via a join
func (db *Database) GetPostCategory(postID int) ([]*models.Category, error) {
	rows, err := db.Connection.Query(`SELECT categories.id, categories.category_type FROM categories JOIN post_categories ON categories.id = post_categories.category_id WHERE post_id = ?`, postID)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve post categories: %v", err)
	}
	defer rows.Close()

	var categories []*models.Category

	for rows.Next() {
		category := &models.Category{}

		err := rows.Scan(&category.ID, &category.CategoryType)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post categories: %v", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteraion: %v", err)
	}

	return categories, nil
}

// GetAllCategories returns a list of all available categories in the database
func (db *Database) GetAllCategories() ([]*models.Category, error) {
	rows, err := db.Connection.Query(`SELECT id, category_type FROM categories`)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve categories: %v", err)
	}
	defer rows.Close()

	var categories []*models.Category

	for rows.Next() {
		category := &models.Category{}

		err := rows.Scan(&category.ID, &category.CategoryType)
		if err != nil {
			return nil, fmt.Errorf("failed to scan categories: %v", err)
		}
		categories = append(categories, category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %v", err)
	}
	return categories, nil
}
