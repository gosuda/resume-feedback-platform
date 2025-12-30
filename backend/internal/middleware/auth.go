package middleware

import (
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/service"
)

const (
	ContextKeyUserID = "user_id"
	ContextKeyUser   = "user"
)

type AuthMiddleware struct {
	tokenService *service.TokenService
}

func NewAuthMiddleware(tokenService *service.TokenService) *AuthMiddleware {
	return &AuthMiddleware{
		tokenService: tokenService,
	}
}

func (m *AuthMiddleware) Authenticate() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return unauthorizedError(c, "Missing authorization header")
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return unauthorizedError(c, "Invalid authorization header format")
			}

			token := parts[1]
			claims, err := m.tokenService.ValidateToken(token)
			if err != nil {
				return unauthorizedError(c, "Invalid or expired token")
			}

			c.Set(ContextKeyUserID, claims.UserID)
			return next(c)
		}
	}
}

func unauthorizedError(c echo.Context, message string) error {
	return c.JSON(http.StatusUnauthorized, map[string]string{
		"code":    "UNAUTHORIZED",
		"message": message,
	})
}

func (m *AuthMiddleware) OptionalAuth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c echo.Context) error {
			authHeader := c.Request().Header.Get("Authorization")
			if authHeader == "" {
				return next(c)
			}

			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
				return next(c)
			}

			token := parts[1]
			claims, err := m.tokenService.ValidateToken(token)
			if err != nil {
				return next(c)
			}

			c.Set(ContextKeyUserID, claims.UserID)
			return next(c)
		}
	}
}

func GetUserID(c echo.Context) (uuid.UUID, bool) {
	userID, ok := c.Get(ContextKeyUserID).(uuid.UUID)
	return userID, ok
}

func MustGetUserID(c echo.Context) uuid.UUID {
	userID, ok := GetUserID(c)
	if !ok {
		return uuid.Nil
	}
	return userID
}
