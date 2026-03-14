package handlers

import (
	"fmt"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

func (e Env) PostLikeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	postIDString := r.FormValue("postID")
	postID, err := strconv.Atoi(postIDString)
	if err != nil {
		utils.RenderErrorTemplate(w, 400)
		return
	}

	valueString := r.FormValue("value")
	value, err := strconv.Atoi(valueString)
	if err != nil {
		utils.RenderErrorTemplate(w, 400)
		return
	}

	err = e.DB.TogglePostLike(userID, postID, value)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}

func (e Env) CommentLikeHandler(w http.ResponseWriter, r *http.Request, userID int) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}

	commentIDString := r.FormValue("commentID")
	commentID, err := strconv.Atoi(commentIDString)
	if err != nil {
		utils.RenderErrorTemplate(w, 400)
		return
	}

	valueString := r.FormValue("value")
	value, err := strconv.Atoi(valueString)
	if err != nil {
		utils.RenderErrorTemplate(w, 400)
		return
	}

	err = e.DB.ToggleCommentLike(userID, commentID, value)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	postID, err := e.DB.GetPostIDByComment(commentID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}
