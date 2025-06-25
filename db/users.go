package db

import (
	"database/sql"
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
	stmt, err := dbConn.Prepare("INSERT INTO user(email, username, password_hash) VALUES (?, ?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	res, err := stmt.Exec(email, username, passwordHash)
	if err != nil {
		return err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return err
	}
	log.Printf("Inserted user with ID: %d", id)
	return nil
}

func EmailExists(db *sql.DB, email string) (bool, error) {
	var exists bool
	query := "SELECT EXISTS(SELECT 1 FROM user WHERE email = ?)"
	err := db.QueryRow(query, email).Scan(&exists)
	return exists, err
}
