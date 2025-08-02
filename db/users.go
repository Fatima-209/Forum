package db

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
)

// ListUsers returns all users (for debugging/admin)
func ListUsers(db *sql.DB) error {
	rows, err := db.Query("SELECT user_id, email, username FROM users")
	if err != nil {
		return fmt.Errorf("query failed: %w", err)
	}
	defer rows.Close()

	log.Println("Users:")
	for rows.Next() {
		var id int
		var email, username string
		if err := rows.Scan(&id, &email, &username); err != nil {
			return fmt.Errorf("row scan failed: %w", err)
		}
		log.Printf("ID: %d, Email: %s, Username: %s", id, email, username)
	}
	return rows.Err()
}

// AddUser inserts a new user into the database
func AddUser(dbConn *sql.DB, email, username, passwordHash string) error {
	query := `INSERT INTO users (email, username, password_hash) VALUES (?, ?, ?)`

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

// EmailExists checks if an email is already registered
func EmailExists(db *sql.DB, email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM users WHERE email = ?)"
	err := db.QueryRow(query, email).Scan(&exists)
	if err != nil {
		return false, fmt.Errorf("email check failed: %w", err)
	}
	return exists, nil
}

// GetUserByEmail retrieves a user by email (for login)
func GetUserByEmail(db *sql.DB, email string) (*User, error) {
	var user User
	query := "SELECT user_id, email, username, password_hash FROM users WHERE email = ?"
	err := db.QueryRow(query, email).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("user not found or scan failed: %w", err)
	}
	return &user, nil
}

func ConfirmPasswordMatch(password, confirmPassword string) error {
	if password != confirmPassword {
		return errors.New("mismatch")
	}
	return nil
}

// GetUserByID retrieves a user by their ID (used for session auth)
func GetUserByID(db *sql.DB, userID int) (*User, error) {
	var user User
	query := "SELECT user_id, email, username, password_hash FROM users WHERE user_id = ?"
	err := db.QueryRow(query, userID).Scan(&user.ID, &user.Email, &user.Username, &user.PasswordHash)
	if err != nil {
		return nil, fmt.Errorf("failed to get user by ID: %w", err)
	}
	return &user, nil
}

// User represents a user in the system
