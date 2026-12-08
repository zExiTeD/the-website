package server

import (
	"fmt"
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
	fmt.Println("CALLBACK REACHED")
	fmt.Println("METHOD:", r.Method)
	fmt.Println("PATH:", r.URL.Path)
	fmt.Println("STATE:", r.URL.Query().Get("state"))
	fmt.Println("CODE:", r.URL.Query().Get("code"))
	fmt.Println("ERROR:", r.URL.Query().Get("error"))

	cookie, err := r.Cookie("oauth_state")
	if err != nil {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	state := r.URL.Query().Get("state")

	fmt.Println("Cookie State:", cookie.Value)
	fmt.Println("Google State:", state)

	if state == "" || state != cookie.Value {
		render(w, "authentication_fail", PageData{Title: "authentication_fail"})
		//http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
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

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}
	token, err := s.App.Auth.OAuthConfig.Exchange(
		r.Context(),
		code,
	)
	if err != nil {
		http.Error(w, "Token exchange failed", http.StatusInternalServerError)
		return
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "Missing ID token", http.StatusInternalServerError)
		return
	}

	idToken, err := s.App.Auth.Verifier.Verify(
		r.Context(),
		rawIDToken,
	)
	if err != nil {
		http.Error(w, "ID token verification failed", http.StatusUnauthorized)
		return
	}

	var user GoogleUser

	if err := idToken.Claims(&user); err != nil {
		http.Error(w, "Failed to read user information", http.StatusInternalServerError)
		return
	}

	if !user.EmailVerified {
		http.Error(w, "Google email is not verified", http.StatusUnauthorized)
		return
	}

	fmt.Printf("%+v\n", user)

	render(w, "registration", PageData{Title: "Registration"})

	// Continue with OAuth token exchange...
}

type GoogleUser struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}
