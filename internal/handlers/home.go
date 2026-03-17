package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// HomeHandler manages the root route, displaying posts based on optional filters such as categories, likes, or authorship
func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.URL.Path != "/" {
		utils.RenderErrorTemplate(w, 404, userID)
		return
	}

	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405, userID)
		return
	}

	posts := []*models.Post{}
	var err error
	var pageTitle string
	filter := r.URL.Query().Get("filter")

	switch filter {
	case "":
		pageTitle = "RECENT POSTS"
		posts, err = e.DB.GetPosts()

	case "liked", "posted":
		if userID <= 0 {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}

		if filter == "liked" {
			pageTitle = "LIKED POSTS"
			posts, err = e.DB.GetLikedPostsByUser(userID, 1)
		} else {
			pageTitle = "MY POSTS"
			posts, err = e.DB.GetPostsByUser(userID)
		}
	case "category":
		pageTitle = "FILTERED POSTS"
		var ids []int

		for _, s := range r.URL.Query()["category"] {
			if id, convErr := strconv.Atoi(s); convErr == nil {
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			utils.RenderErrorTemplate(w, 400, userID)
			return
		}
		posts, err = e.DB.GetPostsByCategory(ids)
	default:
		utils.RenderErrorTemplate(w, 404, userID)
		return
	}

	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	categories, err := e.DB.GetAllCategories()
	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	username, err := e.DB.GetUsernameByID(userID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	utils.RenderTemplate(w, "home.html", models.HomeView{
		BaseView: models.BaseView{
			LoggedIn:    userID > 0,
			Username:    username,
			ShowWelcome: (filter != "liked" && filter != "posted"),
		},
		Posts:         posts,
		AllCategories: categories,
		PageTitle:     pageTitle,
	})
}
