package oauth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"golang.org/x/oauth2"
)

var naverEndpoint = oauth2.Endpoint{
	AuthURL:  "https://nid.naver.com/oauth2.0/authorize",
	TokenURL: "https://nid.naver.com/oauth2.0/token",
}

type NaverProvider struct {
	config *oauth2.Config
}

func NewNaverProvider(clientID, clientSecret, redirectURL string) *NaverProvider {
	return &NaverProvider{
		config: &oauth2.Config{
			ClientID:     clientID,
			ClientSecret: clientSecret,
			RedirectURL:  redirectURL,
			Endpoint:     naverEndpoint,
		},
	}
}

func (p *NaverProvider) Name() string {
	return "naver"
}

func (p *NaverProvider) GetAuthURL(state string) string {
	return p.config.AuthCodeURL(state)
}

func (p *NaverProvider) Exchange(ctx context.Context, code string) (*oauth2.Token, error) {
	return p.config.Exchange(ctx, code)
}

func (p *NaverProvider) GetUserInfo(ctx context.Context, token *oauth2.Token) (*UserInfo, error) {
	client := p.config.Client(ctx, token)
	resp, err := client.Get("https://openapi.naver.com/v1/nid/me")
	if err != nil {
		return nil, fmt.Errorf("failed to get user info: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("user info request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var data struct {
		ResultCode string `json:"resultcode"`
		Message    string `json:"message"`
		Response   struct {
			ID           string `json:"id"`
			Email        string `json:"email"`
			Name         string `json:"name"`
			Nickname     string `json:"nickname"`
			ProfileImage string `json:"profile_image"`
		} `json:"response"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("failed to decode user info: %w", err)
	}

	if data.ResultCode != "00" {
		return nil, fmt.Errorf("naver API error: %s", data.Message)
	}

	name := data.Response.Nickname
	if name == "" {
		name = data.Response.Name
	}

	return &UserInfo{
		ID:         data.Response.ID,
		Email:      data.Response.Email,
		Name:       name,
		PictureURL: data.Response.ProfileImage,
	}, nil
}
