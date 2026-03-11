package utils

import (
	"fmt"
	"forum/internal/models"
	"html/template"
	"log"
	"net/http"
)

func RenderTemplate(w http.ResponseWriter, templatePath string, data any) {
	path := fmt.Sprintf("./web/templates/%s", templatePath)
	t, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	err = t.Execute(w, data)
	if err != nil {
		log.Println("Error found when attempting to execute template")
		return
	}
}

func RenderErrorTemplate(w http.ResponseWriter, statusCode int) {
	e := models.ErrorView{
		ErrorCode: statusCode,
		ErrorText: http.StatusText(statusCode),
	}

	w.WriteHeader(e.ErrorCode)

	path := fmt.Sprintf("errors/%d.html", e.ErrorCode)

	RenderTemplate(w, path, e)
}
