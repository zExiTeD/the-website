package main

import (
	"log"
	"net/http"

	"zExiTeD/webSite/internal/app"
	"zExiTeD/webSite/internal/server"
)

func main() {
	application, err := app.Init()
	if err != nil {
		log.Fatal(err)
	}

	server := server.New(application)

	mux := http.NewServeMux()
	server.RegisterRoutes(mux)

	log.Println("Server running on http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
