package handlers

import (
	"forum/internal/utils"
	"html/template"
	"net/http"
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

		// Render post creation form
		t, err := template.ParseFiles("./templates/post.html")
		if err != nil {
			http.Error(w, "Internal server error", http.StatusInternalServerError)
			return
		}

		t.Execute(w, nil)

	case http.MethodPost:
		// Identity Verification
		cookie, err := r.Cookie("forum_session")
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		userID, err := e.DB.GetUserIDFromSession(cookie.Value)
		if err != nil || userID <= 0 {
			http.Error(w, "Invalid session", http.StatusUnauthorized)
			return
		}

		// Input Parsing
		title := r.FormValue("title")
		content := r.FormValue("content")

		err = utils.ValidatePost(title, content)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		_, err = e.DB.CreatePost(title, content, userID)
		if err != nil {
			http.Error(w, "Failed to save post", http.StatusInternalServerError)
			return
		}

		http.Redirect(w, r, "/", http.StatusSeeOther)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}
