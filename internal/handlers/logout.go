package handlers

import (
	"forum/internal/utils"
	"net/http"
)

// LogoutHandler manages the /logout route, deleting the session from the database and clearing the session cookie from the browser.
func (e Env) LogoutHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}
	
	cookie, _ := r.Cookie("forum_session")

	e.DB.DeleteSession(cookie.Value)

	http.SetCookie(w, &http.Cookie{
		Name:   "forum_session",
		Value:  "",
		Path:   "/",
		MaxAge: -1,
		HttpOnly: true,
	})

	http.Redirect(w, r, "/", http.StatusSeeOther)
}
