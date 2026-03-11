package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
)

// HomeHandler manages the root route, displaying all posts and identifying the user's auth status
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	// Data Retreival
	posts, err := e.DB.GetPosts()
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	// Auth State Detection
	view := models.HomeView{
		Posts: posts,
	}

	cookie, err := r.Cookie("forum_session")
	if err == nil {
		userID, _ := e.DB.GetUserIDFromSession(cookie.Value)
		if userID > 0 {
			view.LoggedIn = true
		}
	}

	// Rendering
	utils.RenderTemplate(w, "home.html", view)
}
