package models

import (
	"fmt"
	"time"
)

// Post represents a blog post created by a registered user
type Post struct {
	ID        int
	Title     string
	Content   string
	CreatedAt time.Time
	UserID    int
}

// CreatePost inserts a new post and returns the newly created ID.
func (db *Database) CreatePost(title, content string, userID int) (int, error) {
	createdAt := time.Now()

	result, err := db.Connection.Exec(`INSERT INTO posts(title, content, created_at, user_id) VALUES(?,?,?,?)`, title, content, createdAt, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to insert post: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to retrieve last insert id: %v", err)
	}

	return int(id), nil
}

// GetPosts retrieves all posts from the database, newest first.
func (db *Database) GetPosts() ([]*Post, error) {
	rows, err := db.Connection.Query(`SELECT id, title, content, created_at, user_id FROM posts ORDER BY created_at DESC`)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*Post

	for rows.Next() {
		post := &Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %v", err)
		}
		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteraion: %v", err)
	}

	return posts, nil
}
