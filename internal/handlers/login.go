package handlers

import (
	"forum/internal/utils"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// LoginHandler manages the /login route, serving the form or authenticating credentials.
func (e Env) LoginHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Bounce users who are already logged in to home page
		cookie, err := r.Cookie("forum_session")
		if err == nil {
			userID, _ := e.DB.GetUserIDFromSession(cookie.Value)

			if userID > 0 {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
		}

		// Render login page
		t, err := template.ParseFiles("./templates/login.html")
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		t.Execute(w, nil)

	case http.MethodPost:
		// Input parsing
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Identity verification
		user, err := e.DB.GetUserByEmail(email)
		if err != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}
		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
			http.Error(w, "Invalid email or password", http.StatusUnauthorized)
			return
		}

		// Session Creation
		token, err := utils.GenerateUUID()
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		session, err := e.DB.CreateSession(user.ID, token)
		if err != nil {
			http.Error(w, "Internal server error", http.StatusBadRequest)
			return
		}

		// Set secure cookie and redirect
		cookie := &http.Cookie{
			Name:     "forum_session",
			Value:    session.Cookie,
			Expires:  session.ExpiresAt,
			HttpOnly: true,
			Path:     "/",
		}
		http.SetCookie(w, cookie)

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
