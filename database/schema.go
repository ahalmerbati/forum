package database

import (
	"database/sql"
	"fmt"
)

// InitSchema executes a series of query statements to ensure the database structure is present.
// It uses 'IF NOT EXISTS' to allow safe re-runs during application startup.
func InitSchema(db *sql.DB) error {
	queries := []string{
		// users table
		`CREATE TABLE IF NOT EXISTS users (
id INTEGER PRIMARY KEY AUTOINCREMENT,
username TEXT UNIQUE,
email TEXT UNIQUE,
password_hash TEXT
);`,
		// sessions table
		`CREATE TABLE IF NOT EXISTS sessions (
id INTEGER PRIMARY KEY AUTOINCREMENT,
cookie TEXT,
expires_at DATETIME,
user_id INTEGER,
FOREIGN KEY (user_id) REFERENCES users(id)
);`,
		// posts table
		`CREATE TABLE IF NOT EXISTS posts (
id INTEGER PRIMARY KEY AUTOINCREMENT,
title TEXT,
content TEXT,
created_at DATETIME,
user_id INTEGER,
FOREIGN KEY (user_id) REFERENCES users(id)
);`,
		// comments table
		`CREATE TABLE IF NOT EXISTS comments (
id INTEGER PRIMARY KEY AUTOINCREMENT,
content TEXT,
created_at DATETIME,
user_id INTEGER,
post_id INTEGER,
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (post_id) REFERENCES posts(id)
);`,
		// post_likes table
		`CREATE TABLE IF NOT EXISTS posts_likes (
id INTEGER PRIMARY KEY AUTOINCREMENT,
value INTEGER,
created_at DATETIME,
user_id INTEGER,
post_id INTEGER,
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (post_id) REFERENCES posts(id)
);`,
		// comments_likes table
		`CREATE TABLE IF NOT EXISTS comments_likes (
id INTEGER PRIMARY KEY AUTOINCREMENT,
value INTEGER,
created_at DATETIME,
user_id INTEGER,
comment_id INTEGER,
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (comment_id) REFERENCES comments(id)
);`,
		// categories table
		`CREATE TABLE IF NOT EXISTS categories (
id INTEGER PRIMARY KEY AUTOINCREMENT,
category_type TEXT
);`,
		// post_categories table
		`CREATE TABLE IF NOT EXISTS post_categories (
post_id INTEGER,
category_id INTEGER,
FOREIGN KEY (post_id) REFERENCES posts(id),
FOREIGN KEY (category_id) REFERENCES categories(id)
);`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}
	return nil
}
