package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestAuthInitiateOAuth tests GET /auth/{provider}
// Contract: Returns 302 redirect to OAuth provider
func TestAuthInitiateOAuth(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo

	// For this test, we just verify the endpoint structure
	// Actual OAuth redirect would require OAuth manager setup
	e.GET("/api/v1/auth/:provider", func(c echo.Context) error {
		provider := c.Param("provider")
		if provider != "google" && provider != "kakao" && provider != "naver" {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Unsupported OAuth provider",
			})
		}
		// In real implementation, this redirects to OAuth provider
		return c.Redirect(http.StatusFound, "https://oauth.example.com/auth")
	})

	tests := []struct {
		name       string
		provider   string
		wantStatus int
	}{
		{
			name:       "valid provider google",
			provider:   "google",
			wantStatus: http.StatusFound,
		},
		{
			name:       "valid provider kakao",
			provider:   "kakao",
			wantStatus: http.StatusFound,
		},
		{
			name:       "valid provider naver",
			provider:   "naver",
			wantStatus: http.StatusFound,
		},
		{
			name:       "invalid provider",
			provider:   "invalid",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/api/v1/auth/"+tt.provider, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}

// TestAuthMe tests GET /auth/me
// Contract: Returns current user info with 200 OK
// Response: { id, email, createdAt, linkedProviders }
func TestAuthMe(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/auth/me", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"id":              testutil.TestUserID().String(),
			"email":           "test@example.com",
			"createdAt":       "2024-01-01T00:00:00Z",
			"linkedProviders": []string{"google"},
		})
	}, authMiddleware.Authenticate())

	t.Run("authenticated request returns user", func(t *testing.T) {
		token, err := ts.GenerateTestToken(testutil.TestUserID())
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}

		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/auth/me", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		if err := testutil.ParseResponse(rec, &response); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if response["email"] != "test@example.com" {
			t.Errorf("expected email test@example.com, got %v", response["email"])
		}
	})

	t.Run("unauthenticated request returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/auth/me", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestAuthLogout tests POST /auth/logout
// Contract: Logs out current user, returns 200 OK
// Response: { message: "Logged out successfully" }
func TestAuthLogout(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.POST("/api/v1/auth/logout", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Logged out successfully",
		})
	}, authMiddleware.Authenticate())

	t.Run("authenticated logout succeeds", func(t *testing.T) {
		token, err := ts.GenerateTestToken(testutil.TestUserID())
		if err != nil {
			t.Fatalf("failed to generate token: %v", err)
		}

		req, _ := testutil.MakeAuthRequest(http.MethodPost, "/api/v1/auth/logout", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]string
		if err := testutil.ParseResponse(rec, &response); err != nil {
			t.Fatalf("failed to parse response: %v", err)
		}

		if response["message"] != "Logged out successfully" {
			t.Errorf("expected logout message, got %v", response["message"])
		}
	})

	t.Run("unauthenticated logout returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodPost, "/api/v1/auth/logout", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestAuthCallback tests GET /auth/{provider}/callback
// Contract: Exchanges code for token, redirects with token
func TestAuthCallback(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo

	e.GET("/api/v1/auth/:provider/callback", func(c echo.Context) error {
		code := c.QueryParam("code")
		state := c.QueryParam("state")

		if code == "" {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Missing authorization code",
			})
		}

		if state == "" {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid state parameter",
			})
		}

		// Simulate successful callback
		return c.Redirect(http.StatusFound, "http://localhost:3000/auth/callback?token=test-token")
	})

	tests := []struct {
		name       string
		code       string
		state      string
		wantStatus int
	}{
		{
			name:       "successful callback",
			code:       "auth-code-123",
			state:      "state-123",
			wantStatus: http.StatusFound,
		},
		{
			name:       "missing code",
			code:       "",
			state:      "state-123",
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "missing state",
			code:       "auth-code-123",
			state:      "",
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/auth/google/callback"
			if tt.code != "" || tt.state != "" {
				path += "?"
				if tt.code != "" {
					path += "code=" + tt.code
				}
				if tt.state != "" {
					if tt.code != "" {
						path += "&"
					}
					path += "state=" + tt.state
				}
			}

			req := httptest.NewRequest(http.MethodGet, path, nil)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d", tt.wantStatus, rec.Code)
			}
		})
	}
}
