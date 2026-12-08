package server

import (
	"crypto/rand"
	"encoding/hex"

	"zExiTeD/webSite/internal/app"
)

type Server struct {
	App *app.App
}

func New(a *app.App) *Server {
	return &Server{
		App: a,
	}
}

func generateState() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
