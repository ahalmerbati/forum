package database

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
	"time"
)

// CreateComment inserts a new comment on a post and user into the database.
func (db *Database) CreateComment(content string, userID, postID int) error {
	_, err := db.Connection.Exec(
		`INSERT INTO comments(content, created_at, user_id, post_id) VALUES(?,?,?,?)`,
		content, time.Now(), userID, postID,
	)
	if err != nil {
		return fmt.Errorf("failed to insert comment: %v", err)
	}
	return nil
}

// GetCommentsByPostID retrieves all comments for a specific post, newest first.
func (db *Database) GetCommentsByPostID(postID int) ([]*models.Comment, error) {
	query := `
	SELECT comments.id, comments.content, comments.created_at, comments.user_id, comments.post_id, users.username
	FROM comments
	JOIN users ON comments.user_id = users.id
	WHERE comments.post_id = ?
	ORDER BY comments.created_at DESC`

	rows, err := db.Connection.Query(query, postID)
	if err != nil {
		return nil, fmt.Errorf("could not retrieve comments: %v", err)
	}
	defer rows.Close()

	var comments []*models.Comment
	for rows.Next() {
		comment := &models.Comment{}

		err := rows.Scan(&comment.ID, &comment.Content, &comment.CreatedAt, &comment.UserID, &comment.PostID, &comment.AuthorName)
		if err != nil {
			return nil, fmt.Errorf("failed to scan comments: %v", err)
		}
		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error during rows iteraion: %v", err)
	}

	return comments, nil
}

// GetPostIDByComment retrieves the parent post ID for a specific comment
func (db *Database) GetPostIDByComment(commentID int) (int, error) {
	row := db.Connection.QueryRow(`SELECT post_id FROM comments WHERE id = ?`, commentID)

	var postID int
	err := row.Scan(&postID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("database error: %v", err)
	}

	return postID, nil
}
