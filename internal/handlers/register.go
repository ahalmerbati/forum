package handlers

import (
	"forum/internal/utils"
	"html/template"
	"net/http"
	"strings"
)

// RegisterHandler manages the /register route, serving the form or creating new user accounts.
func (e Env) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Bounce users who are already logged in
		cookie, err := r.Cookie("forum_session")
		if err == nil {
			userID, _ := e.DB.GetUserIDFromSession(cookie.Value)
			if userID > 0 {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}

		// Render registration page
		t, err := template.ParseFiles("./templates/register.html")
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		t.Execute(w, nil)

	case http.MethodPost:
		// Input Parsing
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		// Validation
		if password != confirmPassword {
			http.Error(w, "Passwords do not match", http.StatusBadRequest)
			return
		}

		err := utils.ValidateUsername(username)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		err = utils.ValidateEmail(email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = utils.ValidatePassword(password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Create the user
		err = e.DB.CreateUser(username, email, password)
		if err != nil {
			if strings.HasPrefix(err.Error(), "server error") {
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				return
			}
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
