package utils

import (
	"errors"
	"regexp"
	"strings"
)

var EmailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$`)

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
