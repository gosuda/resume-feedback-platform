package oauth

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"sync"

	"github.com/resume-feedback-platform/backend/internal/config"
)

type Manager struct {
	providers map[string]Provider
	states    sync.Map
}

func NewManager(cfg *config.Config) *Manager {
	m := &Manager{
		providers: make(map[string]Provider),
	}

	if cfg.OAuth.Google.ClientID != "" {
		m.RegisterProvider(NewGoogleProvider(
			cfg.OAuth.Google.ClientID,
			cfg.OAuth.Google.ClientSecret,
			cfg.OAuth.Google.RedirectURL,
		))
	}

	if cfg.OAuth.Kakao.ClientID != "" {
		m.RegisterProvider(NewKakaoProvider(
			cfg.OAuth.Kakao.ClientID,
			cfg.OAuth.Kakao.ClientSecret,
			cfg.OAuth.Kakao.RedirectURL,
		))
	}

	if cfg.OAuth.Naver.ClientID != "" {
		m.RegisterProvider(NewNaverProvider(
			cfg.OAuth.Naver.ClientID,
			cfg.OAuth.Naver.ClientSecret,
			cfg.OAuth.Naver.RedirectURL,
		))
	}

	return m
}

func (m *Manager) RegisterProvider(provider Provider) {
	m.providers[provider.Name()] = provider
}

func (m *Manager) GetProvider(name string) (Provider, error) {
	provider, ok := m.providers[name]
	if !ok {
		return nil, fmt.Errorf("unknown OAuth provider: %s", name)
	}
	return provider, nil
}

func (m *Manager) HasProvider(name string) bool {
	_, ok := m.providers[name]
	return ok
}

func (m *Manager) AvailableProviders() []string {
	providers := make([]string, 0, len(m.providers))
	for name := range m.providers {
		providers = append(providers, name)
	}
	return providers
}

func (m *Manager) GenerateState() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("failed to generate state: %w", err)
	}
	state := base64.URLEncoding.EncodeToString(b)
	m.states.Store(state, true)
	return state, nil
}

func (m *Manager) ValidateState(state string) bool {
	if _, ok := m.states.LoadAndDelete(state); ok {
		return true
	}
	return false
}
