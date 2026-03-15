package handlers

import (
	"fmt"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

// CommentHandler processes the submission of new comments, requiring a POST method and a valid post ID
func (e Env) CommentHandler(w http.ResponseWriter, r *http.Request, userID int) {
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

	content := r.FormValue("content")

	err = e.DB.CreateComment(content, userID, postID)
	if err != nil {
		utils.RenderErrorTemplate(w, 500)
		return
	}

	http.Redirect(w, r, fmt.Sprintf("/post/%d", postID), http.StatusSeeOther)
}
