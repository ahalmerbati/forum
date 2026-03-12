package models

import (
	"database/sql"
	"errors"
	"fmt"
	"time"
)

// Comments represents a user's response to a post
type Comment struct {
	ID        int
	Content   string
	CreatedAt time.Time
	UserID    int
	PostID    int
}

// CreateComment inserts a new comment on a post into the database.
func (db *Database) CreateComment(content string, userID, postID int) error {
	createdAt := time.Now()

	_, err := db.Connection.Exec(`INSERT INTO comments(content, created_at, user_id, post_id) VALUES(?,?,?,?)`, content, createdAt, userID, postID)
	if err != nil {
		return fmt.Errorf("failed to insert comment: %v", err)
	}
	return nil
}

// GetCommentsByPostID retrieves all comments for a given post, newest first.
func (db *Database) GetCommentsByPostID(postID int) ([]*Comment, error) {
	rows, err := db.Connection.Query(`SELECT id, content, created_at, user_id, post_id FROM comments WHERE post_id = ? ORDER BY created_at DESC`, postID)

	if err != nil {
		return nil, fmt.Errorf("could not retrieve comments: %v", err)
	}
	defer rows.Close()

	var comments []*Comment

	for rows.Next() {
		comment := &Comment{}

		err := rows.Scan(&comment.ID, &comment.Content, &comment.CreatedAt, &comment.UserID, &comment.PostID)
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
