package handlers

import (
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
		utils.RenderRegisterError(w, "register.html", "", "", "")
		return
	}

	username, email, password, confirm := r.FormValue("username"), r.FormValue("email"), r.FormValue("password"), r.FormValue("confirm_password")

	if username == "" || email == "" || password == "" {
		utils.RenderRegisterError(w, "register.html", "Please fill in all fields!", username, email)
		return
	}

	if password != confirm {
		utils.RenderRegisterError(w, "register.html", "Passwords do not match!", username, email)
		return
	}

	err := utils.ValidateUsername(username)
	if err != nil {
		utils.RenderRegisterError(w, "register.html", err.Error(), username, email)
		return
	}
	err = utils.ValidateEmail(email)
	if err != nil {
		utils.RenderRegisterError(w, "register.html", "Invalid email format.", username, email)
		return
	}

	err = utils.ValidatePassword(password)
	if err != nil {
		utils.RenderRegisterError(w, "register.html", err.Error(), username, email)
		return
	}

	err = e.DB.CreateUser(username, email, password)
	if err != nil {
		utils.RenderRegisterError(w, "register.html", "Username or Email already exists.", username, email)
		return
	}

	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
