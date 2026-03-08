package handlers

import (
	"forum/database/queries"
	"forum/utils"
	"html/template"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

// LoginHandler handles GET and POST requests for the /login route.
// GET serves the login form, POST validates the credentials, creates a session and sets a cookie.
func (e Env) LoginHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet:
		t, err := template.ParseFiles("./templates/login.html")
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		err = t.Execute(w, nil)
		if err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
	case r.Method == http.MethodPost:
		email := r.FormValue("email")
		password := r.FormValue("password")
		user, err := queries.GetUserByEmail(email, e.Database)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
		if err != nil {
			http.Error(w, "invalid password", http.StatusUnauthorized)
			return
		}
		token, err := utils.GenerateUUID()
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		session, err := queries.CreateSession(user.ID, token, e.Database)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		cookie := &http.Cookie{Name: "forum_session", Value: session.Cookie, Expires: session.ExpiresAt}
		http.SetCookie(w, cookie)

		http.Redirect(w, r, "/", http.StatusSeeOther)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

}
