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

	err = tmpl.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, "Rendering error", http.StatusInternalServerError)
	}
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	render(w, "home", PageData{
		Title: "Home",
	})
}

func AboutHandler(w http.ResponseWriter, r *http.Request) {
	render(w, "about", PageData{
		Title: "About",
	})
}
