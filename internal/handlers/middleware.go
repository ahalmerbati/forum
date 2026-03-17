package handlers

import (
	"forum/internal/utils"
	"net/http"
)

// AuthMiddleware restricts access to authenticated users only, redirecting guest users to the login page
func (e Env) AuthMiddleware(next AuthenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			if r.Method != http.MethodGet {
				utils.RenderErrorTemplate(w, 405, 0)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value)
		if err != nil || userID <= 0 {
			http.SetCookie(w, &http.Cookie{
				Name:   "forum_session",
				MaxAge: -1,
			})
			if r.Method != http.MethodGet {
				utils.RenderErrorTemplate(w, 405, 0)
				return
			}
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		next(w, r, userID)
	}
}

// SessionMiddleware identifies the current user for all requests without enforcing a mandatory login
func (e Env) SessionMiddleware(next AuthenticatedHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			next(w, r, 0)
			return
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value)
		if err != nil || userID <= 0 {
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
