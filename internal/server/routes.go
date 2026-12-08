package server

import "net/http"

func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/", s.HomeHandler)
	mux.HandleFunc("/about", s.AboutHandler)
	mux.HandleFunc("/login", s.LoginHandler)
	mux.HandleFunc("/login/auth/google", s.GoogleLoginHandler)
	mux.HandleFunc("/login/auth/google/callback", s.GoogleCallbackHandler)

	mux.Handle("/static/", http.StripPrefix(
		"/static/",
		http.FileServer(http.Dir("static")),
	))
}
