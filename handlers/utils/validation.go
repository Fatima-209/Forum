package utils

import (
	"errors"
	"regexp"
	"strings"
)

var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

const (
	MaxUsernameLength = 20
	MaxEmailLength    = 50
	MinUsernameLength = 3
)

func ValidateUserInput(username, email string) (bool, string) {
	if len(username) < MinUsernameLength || len(username) > MaxUsernameLength {
		return false, "Username must be between 3 and 20 characters."
	}

	if len(email) == 0 || len(email) > MaxEmailLength {
		return false, "Email must be between 1 and 50 characters."
	}

	if !strings.Contains(email, "@") || !strings.Contains(email, ".") {
		return false, "Invalid email format."
	}

	return true, ""
}

// GetValidationErrorMessage maps error codes to user-friendly messages
func GetValidationErrorMessage(code string) string {
	switch code {
	case "exists":
		return "This email is already registered. Try logging in instead."
	case "invalid":
		return "Something went wrong. Please try again."
	case "shortpass":
		return "Password must be at least 6 characters long."
	case "email":
		return "Please enter a valid email address."
	case "empty":
		return "Please fill in all required fields."
	default:
		return ""
	}
}

func ValidateRegistrationInput(email, username, password string) error {
	email = strings.TrimSpace(email)
	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)

	if email == "" || username == "" || password == "" {
		return errors.New("empty")
	}

	if !EmailRegex.MatchString(email) {
		return errors.New("email")
	}

	if len(password) < 6 {
		return errors.New("shortpass")
	}

	return nil
}

// GetLoginErrorMessage maps login error codes to user-friendly messages
func GetLoginErrorMessage(code string) string {
	switch code {
	case "empty":
		return "Please enter both email and password."
	case "email":
		return "Please enter a valid email address."
	case "notfound":
		return "No account found with that email."
	case "password":
		return "Incorrect password. Please try again."
	case "invalid":
		return "Something went wrong. Please try again."
	default:
		return ""
	}

}

func ValidatePostInput(title, content string) (bool, string) {
	if len(title) < 3 || len(title) > 100 {
		return false, "Title must be between 3 and 100 characters."
	}
	if len(content) < 10 || len(content) > 5000 {
		return false, "Content must be between 10 and 5000 characters."
	}
	return true, ""
}

func ValidateCommentInput(content string) (bool, string) {
	if len(content) < 1 || len(content) > 1000 {
		return false, "Comment must be between 1 and 1000 characters."
	}
	return true, ""
}
