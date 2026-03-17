package handlers

import (
	"fmt"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// PostLikeHandler processes likes and dislikes for posts, redirecting the user back to the post detail view
func (e Env) PostLikeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405, userID)
		return
	}

	postID, err := strconv.Atoi(r.FormValue("postID"))
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	err = e.DB.TogglePostLike(userID, postID, value)
	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

// CommentLikeHandler processes likes and dislikes for comments and redirects the user to the parent post's view
func (e Env) CommentLikeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405, userID)
		return
	}

	commentID, err := strconv.Atoi(r.FormValue("commentID"))
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	value, err := strconv.Atoi(r.FormValue("value"))
	if err != nil {
		utils.RenderErrorTemplate(w, 400, userID)
		return
	}

	err = e.DB.ToggleCommentLike(userID, commentID, value)
	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	postID, err := e.DB.GetPostIDByComment(commentID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500, userID)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}
