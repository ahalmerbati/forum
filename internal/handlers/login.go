package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// LoginHandler manages user authentication, verifying credentials and establishing sessions via cookies
func (e Env) LoginHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.URL.Path != "/login" {
		utils.RenderErrorTemplate(w, 404, userID)
		return
	}
	
	switch r.Method {
	case http.MethodGet:
		if userID > 0 {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return

		}
		utils.RenderTemplate(w, "login.html", models.BaseView{
			LoggedIn: false,
			Username: "",
		})

	case http.MethodPost:
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Identity verification
		user, err := e.DB.GetUserByEmail(email)
		if user == nil || err != nil {
			utils.RenderErrorTemplate(w, 401, userID)
			return
		}

		if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)) != nil {
			utils.RenderErrorTemplate(w, 401, userID)
			return
		}

		token, err := utils.GenerateUUID()
		if err != nil {
			utils.RenderErrorTemplate(w, 500, userID)
			return
		}

		session, err := e.DB.CreateSession(user.ID, token)
		if err != nil {
			utils.RenderErrorTemplate(w, 500, userID)
			return
		}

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
		utils.RenderErrorTemplate(w, 405, userID)
	}
}
