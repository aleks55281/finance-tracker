package transport

import (
	"html/template"
	"net/http"
)

func (h *Handler) InitRouter() *http.ServeMux {
	templates = template.Must(template.ParseGlob("static/templates/html/*.html"))
	router := http.NewServeMux()
	router.Handle("/", http.HandlerFunc(h.MainHandler))
	router.Handle("/register", http.HandlerFunc(h.RegHandler))
	router.Handle("/regcompleted", http.HandlerFunc(h.RegCompletedHandler))
	router.Handle("/auth", http.HandlerFunc(h.AuthHandler))
	router.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))
	return router
}
