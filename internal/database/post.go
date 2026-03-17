package database

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"strings"
	"time"
)

// CreatePost inserts a new post into the database and returns the generated post ID
func (db *Database) CreatePost(title, content string, userID int) (int, error) {
	result, err := db.Connection.Exec(
		`INSERT INTO posts(title, content, created_at, user_id) VALUES(?,?,?,?)`,
		title, content, time.Now(), userID,
	)

	if err != nil {
		return 0, fmt.Errorf("failed to insert post: %v", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("failed to get last insert id: %v", err)
	}

	return int(id), nil
}

// GetPosts retrieves all posts from the database with author names, ordered by creation date
func (db *Database) GetPosts() ([]*models.Post, error) {
	query := `
	SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id, users.username
	FROM posts 
	JOIN users ON posts.user_id = users.id
	ORDER BY posts.created_at DESC`

	rows, err := db.Connection.Query(query)
	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID, &post.AuthorName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan post: %v", err)
		}

		categories, err := db.GetPostCategory(post.ID)
		if err == nil {
			post.Categories = categories
		}

		posts = append(posts, post)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteraion: %v", err)
	}

	return posts, nil
}

// GetPostByID retrieves a single post by its ID, including the author's username
func (db *Database) GetPostByID(postID int) (*models.Post, error) {
	query := `
	SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id, users.username
	FROM posts 
	JOIN users ON posts.user_id = users.id
	WHERE posts.id = ?`

	post := &models.Post{}

	err := db.Connection.QueryRow(query, postID).Scan(
		&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID, &post.AuthorName,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, fmt.Errorf("database error: %v", err)
	}

	return post, nil
}

// GetPostsByCategory retrieves posts that match a specific set of category IDs
func (db *Database) GetPostsByCategory(categoryIDs []int) ([]*models.Post, error) {
	placeholders := strings.Repeat("?,", len(categoryIDs))
	placeholders = placeholders[:len(placeholders)-1]

	args := make([]any, len(categoryIDs))
	for i, id := range categoryIDs {
		args[i] = id
	}

	args = append(args, len(categoryIDs))

	query := fmt.Sprintf(`
	SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id, users.username
	FROM posts 
	JOIN users ON posts.user_id = users.id 
	JOIN post_categories ON posts.id = post_categories.post_id
	WHERE post_categories.category_id IN (%s) 
	GROUP BY posts.id 
	HAVING COUNT(post_categories.category_id) = ?`, placeholders)

	rows, err := db.Connection.Query(query, args...)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID, &post.AuthorName)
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

// GetPostsByUser retrieves all posts created by a specific user ID
func (db *Database) GetPostsByUser(userID int) ([]*models.Post, error) {
	query := `
	SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id, users.username
	FROM posts
	JOIN users ON posts.user_id = users.id
	WHERE posts.user_id = ?
	ORDER BY posts.created_at DESC`

	rows, err := db.Connection.Query(query, userID)
	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID, &post.AuthorName)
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

// GetLikedPostsByUser retrieves posts that a user has specifically liked or disliked
func (db *Database) GetLikedPostsByUser(userID, value int) ([]*models.Post, error) {
	query := `
	SELECT posts.id, posts.title, posts.content, posts.created_at, posts.user_id, users.username
	FROM posts
	JOIN users ON posts.user_id = users.id
	JOIN posts_likes ON posts.id = posts_likes.post_id
	WHERE posts_likes.user_id = ? AND posts_likes.value = ?`

	rows, err := db.Connection.Query(query, userID, value)
	if err != nil {
		return nil, fmt.Errorf("could not retrieve posts: %v", err)
	}
	defer rows.Close()

	var posts []*models.Post
	for rows.Next() {
		post := &models.Post{}
		err := rows.Scan(&post.ID, &post.Title, &post.Content, &post.CreatedAt, &post.UserID, &post.AuthorName)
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
