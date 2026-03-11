package handlers

import (
	"forum/internal/utils"
	"net/http"
)

// LogoutHandler manages the /logout route, deleting the session from the database and clearing the session cookie from the browser.
func (e Env) LogoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	cookie, err := r.Cookie("forum_session")
	if err != nil {
		return
	}

	err = e.DB.DeleteSession(cookie.Value)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	cleared := &http.Cookie{
		Name: "forum_session",
		MaxAge: -1,
	}

	http.SetCookie(w, cleared)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
