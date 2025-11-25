package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/antigravity/reddit-clone-payments/internal/config"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

type OAuthProvider struct {
	Config *oauth2.Config
}

func NewGoogleProvider(cfg *config.Config) *OAuthProvider {
	return &OAuthProvider{
		Config: &oauth2.Config{
			ClientID:     cfg.OAuthClientID,
			ClientSecret: cfg.OAuthClientSecret,
			RedirectURL:  cfg.OAuthRedirectURL,
			Scopes:       []string{"https://www.googleapis.com/auth/userinfo.email", "https://www.googleapis.com/auth/userinfo.profile"},
			Endpoint:     google.Endpoint,
		},
	}
}

func (p *OAuthProvider) GetLoginURL(state string) string {
	return p.Config.AuthCodeURL(state)
}

func (p *OAuthProvider) GetUserFromCode(ctx context.Context, code string) (*GoogleUser, error) {
	token, err := p.Config.Exchange(ctx, code)
	if err != nil {
		return nil, fmt.Errorf("code exchange failed: %s", err.Error())
	}

	client := p.Config.Client(ctx, token)
	resp, err := client.Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %s", err.Error())
	}
	defer resp.Body.Close()

	var user GoogleUser
	if err := json.NewDecoder(resp.Body).Decode(&user); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %s", err.Error())
	}

	return &user, nil
}

type GoogleUser struct {
	ID    string `json:"id"`
	Email string `json:"email"`
	Name  string `json:"name"`
}
