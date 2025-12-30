package testutil

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"time"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/service"
)

// TestServer wraps Echo for testing
type TestServer struct {
	Echo         *echo.Echo
	TokenService *service.TokenService
}

// NewTestServer creates a new test server instance
func NewTestServer() *TestServer {
	e := echo.New()
	tokenService := service.NewTokenService("test-secret-key-for-testing-only-32chars!", 24*time.Hour)

	return &TestServer{
		Echo:         e,
		TokenService: tokenService,
	}
}

// AuthMiddleware returns the auth middleware for testing
func (ts *TestServer) AuthMiddleware() *middleware.AuthMiddleware {
	return middleware.NewAuthMiddleware(ts.TokenService)
}

// GenerateTestToken creates a valid JWT token for testing
func (ts *TestServer) GenerateTestToken(userID uuid.UUID) (string, error) {
	token, _, err := ts.TokenService.GenerateToken(userID)
	return token, err
}

// TestUser creates a test user with known values
func TestUser() *models.User {
	return &models.User{
		BaseModel: models.BaseModel{
			ID:        uuid.MustParse("11111111-1111-1111-1111-111111111111"),
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		},
		Email: "test@example.com",
	}
}

// TestUserID returns a consistent test user ID
func TestUserID() uuid.UUID {
	return uuid.MustParse("11111111-1111-1111-1111-111111111111")
}

// MakeRequest creates an HTTP request for testing
func MakeRequest(method, path string, body interface{}) (*http.Request, error) {
	var reqBody *bytes.Buffer
	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reqBody = bytes.NewBuffer(jsonBody)
	} else {
		reqBody = bytes.NewBuffer(nil)
	}

	req := httptest.NewRequest(method, path, reqBody)
	req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	return req, nil
}

// MakeAuthRequest creates an authenticated HTTP request
func MakeAuthRequest(method, path string, body interface{}, token string) (*http.Request, error) {
	req, err := MakeRequest(method, path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set(echo.HeaderAuthorization, "Bearer "+token)
	return req, nil
}

// ParseResponse parses JSON response body into target struct
func ParseResponse(rec *httptest.ResponseRecorder, target interface{}) error {
	return json.Unmarshal(rec.Body.Bytes(), target)
}

// ErrorResponse represents the standard error response format
type ErrorResponse struct {
	Code    string                 `json:"code"`
	Message string                 `json:"message"`
	Details map[string]interface{} `json:"details,omitempty"`
}
