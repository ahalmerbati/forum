package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// HomeHandler manages the root route, displaying all posts and identifying the user's auth status
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	view := models.HomeView{}

	cookie, err := r.Cookie("forum_session")
	var userID int
	if err == nil {
		userID, _ = e.DB.GetUserIDFromSession(cookie.Value)
		if userID > 0 {
			view.LoggedIn = true
		}
	}

	posts := []*models.Post{}

	filter := r.URL.Query().Get("filter")

	switch filter {
	case "liked":
		if view.LoggedIn {
			posts, err = e.DB.GetLikedPostsByUser(userID, 1)
			if err != nil {
				utils.RenderErrorTemplate(w, 500)
				return
			}
		} else {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
	case "posted":
		if view.LoggedIn {
			posts, err = e.DB.GetPostsByUser(userID)
			if err != nil {
				utils.RenderErrorTemplate(w, 500)
				return
			}
		} else {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

	case "category":
		categories := r.URL.Query()["category"]

		if len(categories) == 0 {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		var categoryIDs []int
		for _, catStr := range categories {
			categoryID, err := strconv.Atoi(catStr)

			if err != nil {
				utils.RenderErrorTemplate(w, 400)
				return
			}
			categoryIDs = append(categoryIDs, categoryID)
		}

		posts, err = e.DB.GetPostsByCategory(categoryIDs)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}
	default:
		posts, err = e.DB.GetPosts()
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}
	}

	view.Posts = posts
	categories, err := e.DB.GetAllCategories()
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	view.AllCategories = categories

	// Rendering
	utils.RenderTemplate(w, "home.html", view)
}
