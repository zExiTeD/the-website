package app

import (
	"context"
	"fmt"
	"os"

	"zExiTeD/webSite/internal/auth"
)

type App struct {
	Auth *auth.Auth
}

func Init() (*App, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	parh := os.Getenv("PATH")

	fmt.Println(parh)

	if clientID == "" || clientSecret == "" {
		return nil, fmt.Errorf("missing Google OAuth credentials")
	}

	authInstance, err := auth.NewAuth(
		context.Background(),
		clientID,
		clientSecret,
		"http://localhost:8080/login/auth/google/callback",
	)
	if err != nil {
		return nil, err
	}

	return &App{
		Auth: authInstance,
	}, nil
}
