package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// HomeHandler manages the root route, displaying posts based on optional filters such as categories, likes, or authorship
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	posts := []*models.Post{}
	var err error
	filter := r.URL.Query().Get("filter")

	switch filter {
	case "liked", "posted":
		if userID <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if filter == "liked" {
			posts, err = e.DB.GetLikedPostsByUser(userID, 1)
		} else {
			posts, err = e.DB.GetPostsByUser(userID)
		}
	case "category":
		var ids []int

		for _, s := range r.URL.Query()["category"] {
			if id, convErr := strconv.Atoi(s); convErr == nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			utils.RenderErrorTemplate(w, 400)
			return
		}
		posts, err = e.DB.GetPostsByCategory(ids)
	default:
		posts, err = e.DB.GetPosts()
	}

	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	categories, err := e.DB.GetAllCategories()
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	username, err := e.DB.GetUsernameByID(userID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	utils.RenderTemplate(w, "home.html", models.HomeView{
		BaseView: models.BaseView{
			LoggedIn: userID > 0,
			Username: username,
		},
		Posts:         posts,
		AllCategories: categories,
	})
}
