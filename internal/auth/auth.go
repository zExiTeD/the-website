package auth

import (
	"context"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type Auth struct {
	OAuthConfig oauth2.Config
	Verifier    *oidc.IDTokenVerifier
}

func NewAuth(ctx context.Context, clientID, clientSecret, redirectURL string) (*Auth, error) {
	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}

	config := oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		Endpoint:     google.Endpoint,
		Scopes:       []string{"openid", "profile", "email"},
		RedirectURL:  redirectURL,
	}

	verifier := provider.Verifier(&oidc.Config{
		ClientID: clientID,
	})

	return &Auth{
		OAuthConfig: config,
		Verifier:    verifier,
	}, nil
}

func (a *Auth) GetRedirectURL(state string) string {
	return a.OAuthConfig.AuthCodeURL(state, oauth2.AccessTypeOffline)
}
