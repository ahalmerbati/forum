package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// HomeHandler manages the root route, displaying all posts and identifying the user's auth status
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	view := models.HomeView{}
	view.LoggedIn = userID > 0

	posts := []*models.Post{}
	var err error

	filter := r.URL.Query().Get("filter")

	switch filter {
	case "liked":
		if userID <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		posts, err = e.DB.GetLikedPostsByUser(userID, 1)

	case "posted":
		if userID <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		posts, err = e.DB.GetPostsByUser(userID)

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
	default:
		posts, err = e.DB.GetPosts()
	}

	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return 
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
