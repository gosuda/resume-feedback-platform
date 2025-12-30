package oauth

import (
	"context"

	"golang.org/x/oauth2"
)

type UserInfo struct {
	ID         string
	Email      string
	Name       string
	PictureURL string
}

type Provider interface {
	Name() string
	GetAuthURL(state string) string
	Exchange(ctx context.Context, code string) (*oauth2.Token, error)
	GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error)
}
