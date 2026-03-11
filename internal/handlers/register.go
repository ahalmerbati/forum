package handlers

import (
	"forum/internal/utils"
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
		utils.RenderTemplate(w, "register.html", nil)

	case http.MethodPost:
		// Input Parsing
		username := r.FormValue("username")
		email := r.FormValue("email")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		// Validation
		if password != confirmPassword {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		err := utils.ValidateUsername(username)
		if err != nil {
			utils.RenderErrorTemplate(w, 400)
			return
		}
		err = utils.ValidateEmail(email)
		if err != nil {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		err = utils.ValidatePassword(password)
		if err != nil {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		// Create the user
		err = e.DB.CreateUser(username, email, password)
		if err != nil {
			if strings.HasPrefix(err.Error(), "server error") {
				utils.RenderErrorTemplate(w, 500)
				return
			}
			utils.RenderErrorTemplate(w, 400)
			return
		}

		http.Redirect(w, r, "/login", http.StatusSeeOther)

	default:
		utils.RenderErrorTemplate(w, 405)
	}
}
