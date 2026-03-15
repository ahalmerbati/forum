package database

import (
	"database/sql"
	"fmt"
)

// InitSchema creates the necessary database tables and populates default categories if they do not exist
func InitSchema(db *sql.DB) error {
	queries := []string{
		// users table
		`CREATE TABLE IF NOT EXISTS users (
id INTEGER PRIMARY KEY AUTOINCREMENT,
username TEXT NOT NULL UNIQUE,
email TEXT NOT NULL UNIQUE,
password_hash TEXT NOT NULL
);`,
		// sessions table
		`CREATE TABLE IF NOT EXISTS sessions (
id INTEGER PRIMARY KEY AUTOINCREMENT,
cookie TEXT NOT NULL UNIQUE,
expires_at DATETIME NOT NULL,
user_id INTEGER NOT NULL,
FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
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
FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
);`,
		// post_likes table
		`CREATE TABLE IF NOT EXISTS posts_likes (
id INTEGER PRIMARY KEY AUTOINCREMENT,
value INTEGER NOT NULL,
user_id INTEGER NOT NULL,
post_id INTEGER NOT NULL,
UNIQUE(user_id, post_id),
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (post_id) REFERENCES posts(id) ON DELETE CASCADE
);`,
		// comments_likes table
		`CREATE TABLE IF NOT EXISTS comments_likes (
id INTEGER PRIMARY KEY AUTOINCREMENT,
value INTEGER NOT NULL,
user_id INTEGER NOT NULL,
comment_id INTEGER NOT NULL,
UNIQUE(user_id, comment_id),
FOREIGN KEY (user_id) REFERENCES users(id),
FOREIGN KEY (comment_id) REFERENCES comments(id) ON DELETE CASCADE
);`,
		// categories table
		`CREATE TABLE IF NOT EXISTS categories (
id INTEGER PRIMARY KEY AUTOINCREMENT,
category_type TEXT UNIQUE
);`,
		// post_categories table
		`CREATE TABLE IF NOT EXISTS post_categories (
post_id INTEGER,
category_id INTEGER,
FOREIGN KEY (post_id) REFERENCES posts(id),
FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);`,

		// the pre-defined category types
		`INSERT OR IGNORE INTO categories(category_type) VALUES
		('Technology'), ('Politics'), ('News'), ('Gaming'), ('Sports'), 
		('Science'), ('Entertainment'), ('Food'), ('Travel'), ('Other');`,
	}

	for _, query := range queries {
		_, err := db.Exec(query)
		if err != nil {
			return fmt.Errorf("failed to create table: %v", err)
		}
	}
	return nil
}
