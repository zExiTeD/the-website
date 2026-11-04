package main

import (
    "log"
    "net/http"

    "zExiTeD/webSite/internal/server"
)

func main() {
	mux := http.NewServeMux()

	server.RegisterRoutes(mux)

	log.Println("Server running at http://localhost:8080")

	err := http.ListenAndServe(":8080", mux)
	if err != nil {
		log.Fatal(err)
	}
}
