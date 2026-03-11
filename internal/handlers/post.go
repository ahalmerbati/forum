package handlers

import (
	"forum/internal/models"
	"forum/internal/utils"
	"net/http"
	"strconv"
	"strings"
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
		utils.RenderTemplate(w, "new-post.html", view)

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

		err = e.DB.CreatePost(title, content, userID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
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

	view := models.PostView{}
	view.Post = post
	cookie, err := r.Cookie("forum_session")
	if err == nil {
		userID, _ := e.DB.GetUserIDFromSession(cookie.Value)
		if userID > 0 {
			view.LoggedIn = true
		}
	}
	comments, err := e.DB.GetCommentsByPostID(id)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}
	for _, comment := range comments {
		commentView := &models.CommentView{
			Content:   comment.Content,
			CreatedAt: utils.TimeAgo(comment.CreatedAt),
		}

		commentView.Username, err = e.DB.GetUsernameByID(comment.UserID)
		if err != nil {
			utils.RenderErrorTemplate(w, 500)
			return
		}

		view.Comments = append(view.Comments, commentView)
	}

	utils.RenderTemplate(w, "post.html", view)
}
