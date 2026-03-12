package handlers

import (
	"forum/internal/utils"
	"net/http"
)

func (e Env) PostLikeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}
}

func (e Env) CommentLikeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		utils.RenderErrorTemplate(w, 405)
		return
	}
}
