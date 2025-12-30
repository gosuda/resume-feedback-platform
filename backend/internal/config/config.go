package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server   ServerConfig
	Database *DatabaseConfig
	OAuth    OAuthConfig
	JWT      JWTConfig
	Redis    RedisConfig
}

type ServerConfig struct {
	Port        string
	FrontendURL string
}

type OAuthConfig struct {
	Google GoogleOAuthConfig
	Kakao  KakaoOAuthConfig
	Naver  NaverOAuthConfig
}

type GoogleOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type KakaoOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type NaverOAuthConfig struct {
	ClientID     string
	ClientSecret string
	RedirectURL  string
}

type JWTConfig struct {
	Secret          string
	ExpirationHours int
}

type RedisConfig struct {
	URL string
}

func Load() *Config {
	baseURL := getEnvOrDefault("BASE_URL", "http://localhost:8080")

	return &Config{
		Server: ServerConfig{
			Port:        getEnvOrDefault("PORT", "8080"),
			FrontendURL: getEnvOrDefault("FRONTEND_URL", "http://localhost:3000"),
		},
		Database: NewDatabaseConfig(),
		OAuth: OAuthConfig{
			Google: GoogleOAuthConfig{
				ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
				ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
				RedirectURL:  baseURL + "/api/v1/auth/google/callback",
			},
			Kakao: KakaoOAuthConfig{
				ClientID:     os.Getenv("KAKAO_CLIENT_ID"),
				ClientSecret: os.Getenv("KAKAO_CLIENT_SECRET"),
				RedirectURL:  baseURL + "/api/v1/auth/kakao/callback",
			},
			Naver: NaverOAuthConfig{
				ClientID:     os.Getenv("NAVER_CLIENT_ID"),
				ClientSecret: os.Getenv("NAVER_CLIENT_SECRET"),
				RedirectURL:  baseURL + "/api/v1/auth/naver/callback",
			},
		},
		JWT: JWTConfig{
			Secret:          getEnvOrDefault("SESSION_SECRET", "default-secret-change-in-production"),
			ExpirationHours: getEnvAsIntOrDefault("JWT_EXPIRATION_HOURS", 24),
		},
		Redis: RedisConfig{
			URL: getEnvOrDefault("REDIS_URL", "localhost:6379"),
		},
	}
}

func (c *Config) JWTExpiration() time.Duration {
	return time.Duration(c.JWT.ExpirationHours) * time.Hour
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func getEnvAsIntOrDefault(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
	}
	return defaultValue
}
