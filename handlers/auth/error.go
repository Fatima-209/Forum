package handlers

import (
	"html/template"
	"net/http"
	"path/filepath"
)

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
		http.Error(w, "Something went wrong", http.StatusInternalServerError)
		return
	}

	tmpl.ExecuteTemplate(w, "base", nil)
}
