package app

import (
	"context"
	"fmt"
	"os"

	"zExiTeD/webSite/internal/auth"
	"zExiTeD/webSite/internal/db"
)

type App struct {
	Auth *auth.Auth
	Db   *db.Database
}

func Init() (*App, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	mongo_db_uri := os.Getenv("MONGO_URI")

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("missing Google OAuth credentials")
	}

	auth_instance, err := auth.NewAuth(
		context.Background(),
		clientID,
		clientSecret,
		"http://localhost:8080/login/auth/google/callback",
	)
	if err != nil {
		return nil, err
	}

	database_instance, err := db.Connect(mongo_db_uri)
	if err != nil {
		panic(err)
	}

	return &App{
		Auth: auth_instance,
		Db:   database_instance,
	}, nil
}
