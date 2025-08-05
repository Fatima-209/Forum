package utils

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// RenderError renders a user-friendly error page based on the status code.
func RenderError(w http.ResponseWriter, status int) {
	w.WriteHeader(status)

	tmplDir := filepath.Join("templates", "errors")
	var file string

	switch status {
	case http.StatusNotFound:
		file = "not_found.html"
	case http.StatusUnauthorized:
		file = "unauthorized.html"
	case http.StatusBadRequest:
		file = "bad_request.html"
	case http.StatusForbidden:
		file = "forbidden.html"
	case http.StatusMethodNotAllowed:
		file = "method_not_allowed.html"
	default:
		file = "internal.html"
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/base.html",
		filepath.Join(tmplDir, file),
	)
	if err != nil {
		log.Printf("[RenderError] Failed to parse template (%d): %v", status, err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	err = tmpl.ExecuteTemplate(w, "base", nil)
	if err != nil {
		log.Printf("[RenderError] Failed to execute template (%d): %v", status, err)
		http.Error(w, "Failed to render error page", http.StatusInternalServerError)
	}
}
