package handlers

import (
	"forum/internal/models"
	"html/template"
	"net/http"
)

// HomeView represents the data structure needed to render the home page
type HomeView struct {
	Posts    []*models.Post
	LoggedIn bool
}

// HomeHandler manages the root route, displaying all posts and identifying the user's auth status
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Data Retreival
	posts, err := e.DB.GetPosts()
	if err != nil {
		http.Error(w, "Failed to retrieve forum posts", http.StatusInternalServerError)
		return
	}

	// Auth State Detection
	view := HomeView{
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
	t, err := template.ParseFiles("./templates/home.html")
	if err != nil {
		http.Error(w, "Template configuration error", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, view)
}
