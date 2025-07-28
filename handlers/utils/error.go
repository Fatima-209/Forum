package utils

import (
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// RenderError renders a friendly error page based on HTTP status code.
func RenderError(w http.ResponseWriter, status int) {
	w.WriteHeader(status)

	tmplPath := filepath.Join("templates", "errors")
	var file string

	switch status {
	case http.StatusNotFound:
		file = "not_found.html"
	case http.StatusUnauthorized:
		file = "unauthorized.html"
	case http.StatusBadRequest:
		file = "bad_request.html"
	default:
		file = "internal.html"
	}

	tmpl, err := template.ParseFiles(
		"templates/layouts/base.html",
		filepath.Join(tmplPath, file),
	)
	if err != nil {
		log.Printf("Failed to parse error template: %v", err)
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base", nil); err != nil {
		log.Printf("Failed to render error page: %v", err)
		http.Error(w, "Failed to render error page", http.StatusInternalServerError)
	}
}
