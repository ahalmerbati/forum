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

	baseFile := "./web/templates/base.html"

	pages, err := filepath.Glob("./web/templates/*.html")
	if err != nil {
		return err
	}

	pages = append(pages, "./web/templates/errors/error.html")

	for _, file := range pages {
		if filepath.Base(file) == "base.html" {
			continue
		}

		name, err := filepath.Rel("./web/templates", file)
		if err != nil {
			return err
		}

		// Parse the page + the base layout together
		t, err := template.New(filepath.Base(file)).Funcs(funcMap).ParseFiles(file, baseFile)
		if err != nil {
			return fmt.Errorf("failed to parse %s: %v", name, err)
		}

		templateCache[filepath.ToSlash(name)] = t
	}

	return nil
}

// RenderTemplate retrieves a pre-parsed template from the cache and executes it with the provided data
func RenderTemplate(w http.ResponseWriter, templateName string, data any) {
	t, ok := templateCache[filepath.ToSlash(templateName)]
	if !ok {
		log.Printf("Template %s not found in cache", templateName)
		renderFallbackError(w, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")

	err := t.ExecuteTemplate(w, filepath.Base(templateName), data)
	if err != nil {
		log.Printf("Error executing template %s: %v", templateName, err)
		renderFallbackError(w, http.StatusInternalServerError)
	}
}

// renderFallbackError renders the error template directly to avoid recursion
func renderFallbackError(w http.ResponseWriter, statusCode int) {
	t, ok := templateCache["errors/error.html"]
	if !ok {
		log.Printf("Error template not found in cache - falling back to plain response")
		http.Error(w, http.StatusText(statusCode), statusCode)
		return
	}

	var message string
	switch statusCode {
	case 400:
		message = "Something went wrong with your request. Please check and try again."
	case 404:
		message = "The page you're looking for doesn't exist. It may have been moved."
	case 405:
		message = "That method isn't allowed here. Please try a different request."
	default:
		message = "Oops! Our servers are having a bit of a meltdown. We're working on fixing it."
	}

	e := models.ErrorView{
		BaseView:  models.BaseView{LoggedIn: false},
		ErrorCode: statusCode,
		ErrorText: http.StatusText(statusCode),
		Message:   message,
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(statusCode)
	err := t.ExecuteTemplate(w, "error.html", e)
	if err != nil {
		log.Printf("Error executing error template: %v", err)
		http.Error(w, http.StatusText(statusCode), statusCode)
	}
}

// RenderErrorTemplate generates a standardized error page based on the provided HTTP status code
func RenderErrorTemplate(w http.ResponseWriter, statusCode, userID int) {
	var message string

	switch statusCode {
	case 400:
		message = "Something went wrong with your request. Please check and try again."
	case 404:
		message = "The page you're looking for doesn't exist. It may have been moved."
	case 405:
		message = "That method isn't allowed here. Please try a different request."
	case 500:
		message = "Oops! Our servers are having a bit of a meltdown. We're working on fixing it."
	default:
		message = "An unexpected error occurred."
	}

	e := models.ErrorView{
		BaseView: models.BaseView{
			LoggedIn: userID > 0,
		},
		ErrorCode: statusCode,
		ErrorText: http.StatusText(statusCode),
		Message:   message,
	}

	w.WriteHeader(statusCode)

	RenderTemplate(w, "errors/error.html", e)
}

// RenderAuthError provides a specialized rendering path for authentication pages to display errors while preserving user input
func RenderRegisterError(w http.ResponseWriter, templateName string, errMsg string, username string, email string) {
	RenderTemplate(w, templateName, models.RegisterView{
		BaseView: models.BaseView{
			LoggedIn:     false,
			ErrorMessage: errMsg,
		},
		UsernameValue: username,
		EmailValue:    email,
	})
}

// RenderLoginError re-renders the login page with an error message and preserves the identifier input
func RenderLoginError(w http.ResponseWriter, errMsg string, identifier string) {
	RenderTemplate(w, "login.html", models.LoginView{
		BaseView: models.BaseView{
			LoggedIn:     false,
			ErrorMessage: errMsg,
		},
		IdentifierValue: identifier,
	})
}
