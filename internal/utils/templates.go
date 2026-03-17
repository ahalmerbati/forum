package utils

import (
	"fmt"
	"forum/internal/models"
	"html/template"
	"log"
	"net/http"
	"path/filepath"
)

// templateCache stores parsed HTML templates in memory to optimize rendering performance
var templateCache map[string]*template.Template

// InitTemplates scans the template directories and pre-parses all HTML files into the cache
func InitTemplates() error {
	templateCache = make(map[string]*template.Template)

	funcMap := template.FuncMap{
		"TimeAgo": TimeAgo,
	}

	partialFiles, err := filepath.Glob("./web/templates/partials/*.html")
	if err != nil {
		return err
	}

	rootFiles, err := filepath.Glob("./web/templates/*.html")
	if err != nil {
		return err
	}

	errorFiles, err := filepath.Glob("./web/templates/errors/*.html")
	if err != nil {
		return err
	}

	allFiles := append(rootFiles, errorFiles...)

	for _, file := range allFiles {
		name, err := filepath.Rel("./web/templates", file)
		if err != nil {
			return err
		}

		// Parse the page file together with all partials
		filesToParse := append([]string{file}, partialFiles...)
		t, err := template.New(filepath.Base(file)).Funcs(funcMap).ParseFiles(filesToParse...)
		if err != nil {
			return fmt.Errorf("failed to parse %s: %v", name, err)
		}

		templateCache[name] = t
	}

	return nil
}

// RenderTemplate retrieves a pre-parsed template from the cache and executes it with the provided data
func RenderTemplate(w http.ResponseWriter, templateName string, data any) {
	t, ok := templateCache[templateName]
	if !ok {
		log.Printf("Template %s not found in cache", templateName)
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := t.Execute(w, data)
	if err != nil {
		log.Printf("Error executing template %s: %v", templateName, err)
	}
}

// RenderErrorTemplate generates a standardized error page based on the provided HTTP status code
func RenderErrorTemplate(w http.ResponseWriter, statusCode, userID int) {
	e := models.ErrorView{
		BaseView: models.BaseView{
			LoggedIn: userID > 0,
			Username: "",
		},
		ErrorCode: statusCode,
		ErrorText: http.StatusText(statusCode),
	}

	w.WriteHeader(e.ErrorCode)

	path := fmt.Sprintf("errors/%d.html", e.ErrorCode)

	RenderTemplate(w, path, e)
}
