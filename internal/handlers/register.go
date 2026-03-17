package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
)

// RegisterHandler manages the user registration process, validating input and creating new user accounts
func (e Env) RegisterHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.URL.Path != "/register" {
		utils.RenderErrorTemplate(w, 404, userID)
		return
	}

	if r.Method == http.MethodGet {
		if userID > 0 {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		utils.RenderTemplate(w, "register.html", models.BaseView{
			LoggedIn: false,
			Username: "",
		})
		return
	}

	username, email, password := r.FormValue("username"), r.FormValue("email"), r.FormValue("password")

	if password != r.FormValue("confirm_password") {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	err := utils.ValidateUsername(username)
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}
	err = utils.ValidateEmail(email)
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	err = utils.ValidatePassword(password)
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	err = e.DB.CreateUser(username, email, password)
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
