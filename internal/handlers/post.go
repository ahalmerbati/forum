package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
	"strings"
)

func (e Env) CreatePostHandler(w http.ResponseWriter, r *http.Request) {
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

		postView := models.PostView{}
		postView.LoggedIn = true

		postView.AllCategories, err = e.DB.GetAllCategories()
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		// Render post creation form
		utils.RenderTemplate(w, "new-post.html", postView)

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
		err = r.ParseForm()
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

func (e Env) ViewPostHandler(w http.ResponseWriter, r *http.Request) {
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
	cookie, err := r.Cookie("forum_session")
	if err == nil {
		userID, _ := e.DB.GetUserIDFromSession(cookie.Value)
		if userID > 0 {
			postView.LoggedIn = true
		}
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

		commentView.Username, err = e.DB.GetUsernameByID(comment.UserID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		postView.Comments = append(postView.Comments, commentView)
	}

	utils.RenderTemplate(w, "post.html", postView)
}
