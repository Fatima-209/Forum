package db

import (
	"database/sql"
	"fmt"
	"log"
)

func ListUsers(db *sql.DB) error {
	rows, err := db.Query("SELECT user_id, email, username FROM user")
	if err != nil {
		log.Fatal(err)
	}
	defer rows.Close()

	log.Println("Users:")
	for rows.Next() {
		var id int
		var email, username string
		if err := rows.Scan(&id, &email, &username); err != nil {
			return err
		}
		log.Printf("ID: %d, Email: %s, Username: %s", id, email, username)
	}
	return rows.Err()
}

func AddUser(dbConn *sql.DB, email, username, passwordHash string) error {
	query := `INSERT INTO user (email, username, password_hash) VALUES (?, ?, ?)`

	stmt, err := dbConn.Prepare(query)
	if err != nil {
		return fmt.Errorf("failed to prepare statement: %w", err)
	}
	defer stmt.Close()

	result, err := stmt.Exec(email, username, passwordHash)
	if err != nil {
		return fmt.Errorf("failed to execute insert: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return fmt.Errorf("failed to retrieve last insert ID: %w", err)
	}

	log.Printf("✅ Inserted user successfully with ID: %d", id)
	return nil
}

func EmailExists(db *sql.DB, email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM user WHERE email = ?)"
	err := db.QueryRow(query, email).Scan(&exists)
	return exists, err
}

// GetUserByEmail retrieves a user by email
func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	var user User
	query := "SELECT user_id, email, username, password_hash FROM user WHERE email = ?"
	err := db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
