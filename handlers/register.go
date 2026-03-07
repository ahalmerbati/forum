package handlers

import (
	"forum/database/queries"
	"forum/utils"
	"html/template"
	"net/http"
)

// RegisterHandler handles GET and POST requests for the /register route
// GET serves the registration form while POST validates the credentials and stores the user in the database
func (e Env) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	switch {
	case r.Method == http.MethodGet:
		t, err := template.ParseFiles("./templates/registeration.html")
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
		username := r.FormValue("username")
		err := utils.ValidateUsername(username)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		email := r.FormValue("email")
		err = utils.ValidateEmail(email)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		password := r.FormValue("password")
		err = utils.ValidatePassword(password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		err = queries.AddUser(username, email, password, e.Database)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Redirect(w, r, "/login", http.StatusSeeOther)

	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
