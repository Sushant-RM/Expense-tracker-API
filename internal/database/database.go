package database

import (
	"database/sql"
	"fmt"
	"log"

	_ "modernc.org/sqlite"
)

var DB *sql.DB

func InitDB() {
	var err error
	// Enable foreign keys by adding _foreign_keys=on to the connection string
	// modernc.org/sqlite uses "sqlite" as the driver name
	DB, err = sql.Open("sqlite", "./expenses.db?_pragma=foreign_keys(1)")
	if err != nil {
		log.Fatal(err)
	}

	if err = DB.Ping(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("Connected to SQLite!")
	createTables()
}

func createTables() {
	queries := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT
		);`,
		`CREATE TABLE IF NOT EXISTS groups (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS group_members (
			group_id INTEGER,
			user_id INTEGER,
			PRIMARY KEY (group_id, user_id),
			FOREIGN KEY (group_id) REFERENCES groups(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
		`CREATE TABLE IF NOT EXISTS expenses (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			group_id INTEGER,
			payer_id INTEGER,
			amount INTEGER NOT NULL,
			description TEXT NOT NULL,
			date TEXT NOT NULL,
			FOREIGN KEY (group_id) REFERENCES groups(id),
			FOREIGN KEY (payer_id) REFERENCES users(id)
		);`,
		`CREATE TABLE IF NOT EXISTS expense_splits (
			expense_id INTEGER,
			user_id INTEGER,
			amount INTEGER NOT NULL,
			PRIMARY KEY (expense_id, user_id),
			FOREIGN KEY (expense_id) REFERENCES expenses(id) ON DELETE CASCADE,
			FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
		);`,
	}

	for _, query := range queries {
		_, err := DB.Exec(query)
		if err != nil {
			log.Fatalf("Failed to execute query: %q\nError: %s", query, err)
		}
	}
	fmt.Println("All tables initialized successfully!")
}
