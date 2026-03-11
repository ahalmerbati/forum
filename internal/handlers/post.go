package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
)

func (e Env) PostHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		// Only logged in users can see the Create
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		userID, _ := e.DB.GetUserIDFromSession(cookie.Value)
		if userID <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		view := models.PostView{}
		view.LoggedIn = true

		// Render post creation form
		utils.RenderTemplate(w, "post.html", view)

	case http.MethodPost:
		// Identity Verification
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			utils.RenderErrorTemplate(w, 401)
			return
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value)
		if err != nil || userID <= 0 {
			utils.RenderErrorTemplate(w, 401)
			return
		}

		// Input Parsing
		title := r.FormValue("title")
		content := r.FormValue("content")

		err = utils.ValidatePost(title, content)
		if err != nil {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		_, err = e.DB.CreatePost(title, content, userID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		utils.RenderErrorTemplate(w, 405)
	}
}
