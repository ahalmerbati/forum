package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

// CreatePostHandler manages the creation of new posts, handling both the form display and data submission
func (e Env) CreatePostHandler(w http.ResponseWriter, r *http.Request, userID int) {
	switch r.Method {
	case http.MethodGet:
		postView := models.PostView{}
		postView.LoggedIn = true

		var err error
		postView.AllCategories, err = e.DB.GetAllCategories()
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		username, err := e.DB.GetUsernameByID(userID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}
		postView.Username = username

		utils.RenderTemplate(w, "new-post.html", postView)

	case http.MethodPost:
		err := r.ParseForm()
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}
		categories := r.Form["category"]
		title := r.FormValue("title")
		content := r.FormValue("content")

		err = utils.ValidatePost(title, content)
		if err != nil {
			utils.RenderErrorTemplate(w, 400)
			return
		}

		postID, err := e.DB.CreatePost(title, content, userID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		for _, category := range categories {
			categoryID, err := strconv.Atoi(category)
			if err != nil {
				utils.RenderErrorTemplate(w, 400)
				return
			}
			err = e.DB.CreatePostCategory(postID, categoryID)
			if err != nil {
				utils.RenderErrorTemplate(w, 500)
				return
			}
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		utils.RenderErrorTemplate(w, 405)
	}
}

// ViewPostHandler retrieves a specific post by ID and displays its details, including categories, likes, and comments
func (e Env) ViewPostHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodGet {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	idString, found := strings.CutPrefix(r.URL.Path, "/post/")
	if !found {
		utils.RenderErrorTemplate(w, 404)
		return
	}

	id, err := strconv.Atoi(idString)
	if err != nil {
		utils.RenderErrorTemplate(w, 400)
		return
	}

	post, err := e.DB.GetPostByID(id)
	if post == nil {
		utils.RenderErrorTemplate(w, 404)
		return
	}
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	postView := models.PostView{}
	postView.Post = post
	postView.LoggedIn = userID > 0

	postView.PostCategories, err = e.DB.GetPostCategory(post.ID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	postView.LikeCount, err = e.DB.GetPostLikes(id, 1)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	postView.DislikeCount, err = e.DB.GetPostLikes(id, -1)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	comments, err := e.DB.GetCommentsByPostID(id)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	for _, comment := range comments {
		commentView := &models.CommentView{
			ID:        comment.ID,
			Content:   comment.Content,
			CreatedAt: utils.TimeAgo(comment.CreatedAt),
		}
		commentView.LikeCount, err = e.DB.GetCommentLikes(comment.ID, 1)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}
		commentView.DislikeCount, err = e.DB.GetCommentLikes(comment.ID, -1)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		commentView.LoggedIn = postView.LoggedIn

		commentView.Username = comment.AuthorName

		postView.Comments = append(postView.Comments, commentView)
	}

	username, err := e.DB.GetUsernameByID(userID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	postView.Username = username

	utils.RenderTemplate(w, "post.html", postView)
}
