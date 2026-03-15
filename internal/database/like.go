package database

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internal/models"
)

// TogglePostLike handles the logic for adding, updating, or removing a like/dislike on a post
func (db *Database) TogglePostLike(userID, postID, value int) error {
	row := db.Connection.QueryRow(`SELECT id, value, user_id, post_id FROM posts_likes WHERE user_id = ? AND post_id = ?`, userID, postID)

	postLike := &models.PostLike{}

	err := row.Scan(&postLike.ID, &postLike.Value, &postLike.UserID, &postLike.PostID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, err := db.Connection.Exec(`INSERT INTO posts_likes(value, user_id, post_id) VALUES(?,?,?)`, value, userID, postID)
			if err != nil {
				return fmt.Errorf("failed to insert post like: %v", err)
			}
			return nil
		}
		return fmt.Errorf("database error: %v", err)
	}

	if postLike.Value == value {
		_, err := db.Connection.Exec(`DELETE FROM posts_likes WHERE user_id = ? AND post_id = ?`, userID, postID)
		if err != nil {
			return fmt.Errorf("failed to delete post like: %v", err)
		}
	} else {
		_, err := db.Connection.Exec(`UPDATE posts_likes SET value = ? WHERE user_id = ? AND post_id = ?`, value, userID, postID)
		if err != nil {
			return fmt.Errorf("failed to update post like: %v", err)
		}
	}

	return nil
}

// ToggleCommentLike handles the logic for adding, updating, or removing a like/dislike on a comment
func (db *Database) ToggleCommentLike(userID, commentID, value int) error {
	row := db.Connection.QueryRow(`SELECT id, value, user_id, comment_id FROM comments_likes WHERE user_id = ? AND comment_id = ?`, userID, commentID)

	commentLike := &models.CommentLike{}

	err := row.Scan(&commentLike.ID, &commentLike.Value, &commentLike.UserID, &commentLike.CommentID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			_, err := db.Connection.Exec(`INSERT INTO comments_likes(value, user_id, comment_id) VALUES(?,?,?)`, value, userID, commentID)
			if err != nil {
				return fmt.Errorf("failed to insert comment like: %v", err)
			}
			return nil
		}
		return fmt.Errorf("database error: %v", err)
	}

	if commentLike.Value == value {
		_, err := db.Connection.Exec(`DELETE FROM comments_likes WHERE user_id = ? AND comment_id = ?`, userID, commentID)
		if err != nil {
			return fmt.Errorf("failed to delete comment like: %v", err)
		}
	} else {
		_, err := db.Connection.Exec(`UPDATE comments_likes SET value = ? WHERE user_id = ? AND comment_id = ?`, value, userID, commentID)
		if err != nil {
			return fmt.Errorf("failed to update comment like: %v", err)
		}
	}
	return nil
}

// GetPostLikes returns the total count of likes or dislikes for a specific post based on the provided value
func (db *Database) GetPostLikes(postID, value int) (int, error) {
	row := db.Connection.QueryRow(`SELECT COUNT(*) FROM posts_likes WHERE post_id = ? AND value = ?`, postID, value)

	var postLikeCount int
	err := row.Scan(&postLikeCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("database error: %v", err)
	}

	return postLikeCount, nil
}

// GetCommentLikes returns the total count of likes or dislikes for a specific comment based on the provided value
func (db *Database) GetCommentLikes(commentID, value int) (int, error) {
	row := db.Connection.QueryRow(`SELECT COUNT(*) FROM comments_likes WHERE comment_id = ? AND value = ?`, commentID, value)

	var commentLikeCount int
	err := row.Scan(&commentLikeCount)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, nil
		}
		return 0, fmt.Errorf("database error: %v", err)
	}

	return commentLikeCount, nil
}
