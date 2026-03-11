package handlers

import (
	"fmt"
	"forum/internal/utils"
	"net/http"
	"strconv"
)

func (e Env) CommentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}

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
