package queries

import (
	"database/sql"
	"fmt"
	"forum/database/models"
)

// CreatePost inserts a new post into the database with the given title, content and user ID.
// It returns an error if the query fails.
func CreatePost(title, content string, userID int, db *sql.DB) error {
	_, err := db.Exec(`INSERT INTO posts(title, content, user_id) VALUES(?,?,?)`, title, content, userID)
	if err != nil {
		return fmt.Errorf("could not execute INSER statement into posts: %v", err)
	}
	return nil
}

// GetPosts retrieves all posts from the database.
// It returns a slice of posts or an error if the query or scanning fails.
func GetPost(db *sql.DB) ([]*models.Post, error) {
	rows, err := db.Query(`SELECT * FROM posts`)

	if err != nil {
		return nil, fmt.Errorf("could not display posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post

	for rows.Next() {
		post := &models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("could not scan post row: %v", err)
		}
		posts = append(posts, post)
	}

	return posts, nil
}
