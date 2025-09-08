package sessions

import (
	"database/sql"
	"net/http"
	"time"

	"github.com/google/uuid"
)

// CreateSession creates a new session for a user and stores it in the DB
func CreateSession(db *sql.DB, userID int) (string, error) {
    // Delete any old sessions for this user, only one active session
    _, err := db.Exec(`DELETE FROM sessions WHERE user_id = ?`, userID)
    if err != nil {
        return "", err
    }

    sessionID := uuid.NewString()
    expiration := time.Now().Add(24 * time.Hour)

    _, err = db.Exec(`
        INSERT INTO sessions (session_id, user_id, expires_at) VALUES (?, ?, ?)`,
        sessionID, userID, expiration,
    )
    if err != nil {
        return "", err
    }
    return sessionID, nil
}


// GetUserIDBySession checks if a session is valid and returns the user ID
func GetUserIDBySession(db *sql.DB, sessionID string) (int, error) {
	var userID int
	var expiresAt time.Time

	err := db.QueryRow(`
		SELECT user_id, expires_at FROM sessions
		WHERE session_id = ?`, sessionID).Scan(&userID, &expiresAt)
	if err != nil {
		return 0, err
	}

	if time.Now().After(expiresAt) {
		// Session expired; delete it from DB
		_ = DeleteSession(db, sessionID)
		return 0, sql.ErrNoRows
	}

	return userID, nil
}

// DeleteSession removes a session from the database (used in logout or expiry)
func DeleteSession(db *sql.DB, sessionID string) error {
	_, err := db.Exec("DELETE FROM sessions WHERE session_id = ?", sessionID)
	return err
}

// IsAuthenticated extracts and validates a session cookie, returning userID if authenticated
func IsAuthenticated(db *sql.DB, r *http.Request) (int, bool) {
	cookie, err := r.Cookie("session")
	if err != nil || cookie.Value == "" {
		return 0, false
	}
	userID, err := GetUserIDBySession(db, cookie.Value)
	if err != nil {
		return 0, false
	}
	return userID, true
}
