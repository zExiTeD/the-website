package server

import (
	"html/template"
	"net/http"
)

type PageData struct {
	Title string
}

func render(w http.ResponseWriter, page string, data PageData) {
	tmpl, err := template.ParseFiles(
		"static/html/layouts/base.html",
		"static/html/pages/"+page+".html",
		"static/html/partials/header.html",
		"static/html/partials/footer.html",
	)

	if err != nil {
		http.Error(w, "Template error", http.StatusInternalServerError)
		return
	}

	if err := tmpl.ExecuteTemplate(w, "base", data); err != nil {
		http.Error(w, "Rendering error", http.StatusInternalServerError)
	}
}

func (s *Server) HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	render(w, "home", PageData{Title: "Home"})
}

func (s *Server) AboutHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "about", PageData{Title: "About"})
}

func (s *Server) LoginHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "login", PageData{Title: "Login"})
}

func (s *Server) GoogleLoginHandler(w http.ResponseWriter, r *http.Request) {
	state, err := generateState()
	if err != nil {
		http.Error(w, "Could not generate state", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    state,
		Path:     "/",
		HttpOnly: true,
		Secure:   false, // TODO: true in production with HTTPS
		SameSite: http.SameSiteLaxMode,
		MaxAge:   300,
	})

	url := s.App.Auth.GetRedirectURL(state)

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (s *Server) GoogleCallbackHandler(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	state := r.URL.Query().Get("state")

	if state == "" || state != cookie.Value {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	// State is valid. Delete the cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     "oauth_state",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})

	// Continue with OAuth token exchange...
}
