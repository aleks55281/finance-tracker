package transport

import (
	"html/template"
	"log/slog"
	"net/http"
)

var templates *template.Template

type AuthService interface {
	SignUp()
}
type Handler struct {
	auth AuthService
}

func NewHandler(a AuthService) *Handler {
	return &Handler{auth: a}
}
func (h *Handler) MainHandler(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "mainPage.html", nil); err != nil {
		slog.Error("templaces dont parse", "error", err)
	}

}
func (h *Handler) RegHandler(w http.ResponseWriter, r *http.Request) {
	return
}
