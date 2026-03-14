package handlers

import "net/http"

// AuthMiddleware wraps a handler to ensure the user is logged in
func (e Env) AuthMiddleware(next AuthenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value)
		if err != nil || userID <= 0 {
			// Clear invalid cookie
			http.SetCookie(w, &http.Cookie{
				Name:   "forum_session",
				MaxAge: -1,
			})
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		// Pass the userID to the handler
		next(w, r, userID)
	}
}

// SessionMiddleware
func (e Env) SessionMiddleware(next AuthenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			next(w, r, 0)
			return 
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value) 
		if err != nil || userID <= 0 {
			// Clear invalid cookie
			http.SetCookie(w, &http.Cookie{
				Name:   "forum_session",
				MaxAge: -1,
			})
			next(w, r, 0)
			return
		}

		next(w, r, userID)
	}
}