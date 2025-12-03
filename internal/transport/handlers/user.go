package transport

import (
	"context"
	"fmt"
	"github.com/aleks55281/finance-tracker.git/internal/domain"
	"html/template"
	"log/slog"
	"net/http"
)

var templates *template.Template

type AuthService interface {
	SignUp(ctx context.Context, user domain.User) error
	SignIn(ctx context.Context, userInput domain.UserInput) err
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
	if err := templates.ExecuteTemplate(w, "regPage.html", nil); err != nil {
		slog.Error("form from register dont downoload", "error", err)
	}
}
func (h *Handler) RegCompletedHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		slog.Error("parse dont downoload", "error", err)
	}
	var user domain.User
	user.Login = r.FormValue("login")
	user.Email = r.FormValue("email")
	user.Pass = r.FormValue("pass")

	err := h.auth.SignUp(r.Context(), user)
	if err != nil {
		var dataErr string
		errStr := err.Error()
		switch errStr {
		case "big":
			dataErr = "нет большой буквы"
		case "num":
			dataErr = "должно быть хотя бы одно число"
		case "short":
			dataErr = "пароль слишком маленький"
		default:
			dataErr = errStr
		}
		data := struct {
			User string
			Err  string
		}{User: user.Login, Err: fmt.Sprintf("пароль слишком легкий, %s", dataErr)}

		slog.Error("message dont downoload", "error", err)
		if err := templates.ExecuteTemplate(w, "regPage.html", data); err != nil {
			slog.Error("template dont dpwnoload")
		}
		return
	}
	_, err = w.Write([]byte("вы успешно зарегистрировались"))

	if err != nil {
		slog.Error("sign up is error", "error", err)
	}
}
func (h *Handler) AuthFormHandler(w http.ResponseWriter, r *http.Request) {
	if err := templates.ExecuteTemplate(w, "auth.html", nil); err != nil {
		slog.Error("template auth dont open", "error", err)
		http.Error(w, "template dont open", http.StatusBadRequest)
	}

}
func (h *Handler) AuthHandler(w http.ResponseWriter, r *http.Request){
	if err := r.ParseForm(); err!= nil{
		slog.Error("dont parse form", "error", err)
		http.Error(w, "error:(", http.StatusBadRequest)
	}
	email := r.FormValue("email")
	pass := r.FormValue("pass")
	h.auth.
}
