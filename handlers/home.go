package handlers

import (
	"fmt"
	"net/http"
)

func (e Env) HomeHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Hello world!")
}
