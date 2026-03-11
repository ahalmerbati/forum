package handlers

import (
	"forum/internal/utils"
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
		utils.RenderTemplate(w, "login.html", nil)

	case http.MethodPost:
		// Input parsing
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Identity verification
		user, err := e.DB.GetUserByEmail(email)
		if user == nil || err != nil {
			utils.RenderErrorTemplate(w, 401)
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
			utils.RenderErrorTemplate(w, 401)
			return
		}

		// Session Creation
		token, err := utils.GenerateUUID()
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		session, err := e.DB.CreateSession(user.ID, token)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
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
		utils.RenderErrorTemplate(w, 405)
	}
}
