package models

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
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

// CreatePost inserts a new post to the database
func (db *Database) CreatePost(title, content string, userID int) (int, error) {
	createdAt := time.Now()

	result, err := db.Connection.Exec(`INSERT INTO posts(title, content, created_at, user_id) VALUES(?,?,?,?)`, title, content, createdAt, userID)
	if err != nil {
		return 0, fmt.Errorf("failed to insert post: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %v", err)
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

// GetPostById retrieves a post from the database by their id.
// It returns nil, nil if no matching post is found
func (db *Database) GetPostByID(postID int) (*Post, error) {
	row := db.Connection.QueryRow(`SELECT id, title, content, created_at, user_id FROM posts WHERE id = ?`, postID)

	post := &Post{}

	err := row.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	return post, nil
}

func (db *Database) GetPostsByCategory(categoryIDs []int) ([]*Post, error) {
	placeholders := strings.Repeat("?,", len(categoryIDs))
	placeholders = placeholders[:len(placeholders)-1]

	args := make([]any, len(categoryIDs))
	for i, id := range categoryIDs {
		args[i] = id
	}

	args = append(args, len(categoryIDs))

	query := fmt.Sprintf(`SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id FROM posts JOIN post_categories ON posts.id = post_categories.post_id WHERE post_categories.category_id IN (%s) GROUP BY posts.id HAVING COUNT(post_categories.category_id) = ?`, placeholders)
	
	rows, err := db.Connection.Query(query, args...)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*Post

	for rows.Next() {
		post := &Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan posts: %v", err)
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %v", err)
	}

	return posts, nil
}

func (db *Database) GetPostsByUser(userID int) ([]*Post, error) {
	rows, err := db.Connection.Query(`SELECT id, title, content, created_at, user_id FROM posts WHERE user_id = ?`, userID)
	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*Post

	for rows.Next() {
		post := &Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan posts: %v", err)
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %v", err)
	}

	return posts, nil
}

func (db *Database) GetLikedPostsByUser(userID, value int) ([]*Post, error) {
	rows, err := db.Connection.Query(`SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id FROM posts JOIN posts_likes ON posts.id = posts_likes.post_id WHERE posts_likes.user_id = ? AND value = ?`, userID, value)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*Post

	for rows.Next() {
		post := &Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID)
		if err != nil {
			return nil, fmt.Errorf("failed to scan posts: %v", err)
		}
		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteration: %v", err)
	}

	return posts, nil
}
