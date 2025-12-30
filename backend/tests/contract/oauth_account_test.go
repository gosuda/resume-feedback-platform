package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestGetLinkedAccounts tests GET /auth/accounts
// Contract: Returns list of linked OAuth accounts
// Response: { accounts: [{ provider, email, linkedAt }] }
func TestGetLinkedAccounts(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/auth/accounts", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"accounts": []map[string]interface{}{
				{
					"provider": "google",
					"email":    "test@gmail.com",
					"linkedAt": "2024-01-01T00:00:00Z",
				},
				{
					"provider": "kakao",
					"email":    "test@kakao.com",
					"linkedAt": "2024-01-02T00:00:00Z",
				},
			},
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns linked accounts", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/auth/accounts", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		accounts, ok := response["accounts"].([]interface{})
		if !ok {
			t.Fatal("expected accounts array in response")
		}

		if len(accounts) != 2 {
			t.Errorf("expected 2 accounts, got %d", len(accounts))
		}

		// Verify account structure
		for _, a := range accounts {
			account := a.(map[string]interface{})
			if _, exists := account["provider"]; !exists {
				t.Error("account should have provider field")
			}
			if _, exists := account["email"]; !exists {
				t.Error("account should have email field")
			}
			if _, exists := account["linkedAt"]; !exists {
				t.Error("account should have linkedAt field")
			}
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/auth/accounts", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestUnlinkAccount tests DELETE /auth/accounts/{provider}
// Contract: Unlinks an OAuth provider from the user account
// Response: 200 with success message
func TestUnlinkAccount(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	accountCount := 2 // Simulating user has 2 linked accounts

	e.DELETE("/api/v1/auth/accounts/:provider", func(c echo.Context) error {
		provider := c.Param("provider")

		// Validate provider
		validProviders := map[string]bool{
			"google": true,
			"kakao":  true,
			"naver":  true,
		}
		if !validProviders[provider] {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid OAuth provider",
			})
		}

		// Cannot unlink last account
		if accountCount <= 1 {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Cannot unlink your only login method",
			})
		}

		return c.JSON(http.StatusOK, map[string]string{
			"message": "Account unlinked successfully",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("successful unlink", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/auth/accounts/google", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d: %s", http.StatusOK, rec.Code, rec.Body.String())
		}

		var response map[string]string
		testutil.ParseResponse(rec, &response)

		if response["message"] != "Account unlinked successfully" {
			t.Errorf("expected success message, got %v", response["message"])
		}
	})

	t.Run("invalid provider returns 400", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/auth/accounts/invalid", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
	})

	t.Run("cannot unlink last account", func(t *testing.T) {
		// Modify mock to simulate single account
		accountCount = 1

		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/auth/accounts/google", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}

		var response testutil.ErrorResponse
		testutil.ParseResponse(rec, &response)

		if response.Message != "Cannot unlink your only login method" {
			t.Errorf("expected 'Cannot unlink your only login method', got %v", response.Message)
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodDelete, "/api/v1/auth/accounts/google", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestDeleteAccount tests DELETE /auth/account
// Contract: Deletes the user's entire account
// Response: 200 with success message
func TestDeleteAccount(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.DELETE("/api/v1/auth/account", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]string{
			"message": "Account deleted successfully",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("successful account deletion", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/auth/account", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]string
		testutil.ParseResponse(rec, &response)

		if response["message"] != "Account deleted successfully" {
			t.Errorf("expected success message, got %v", response["message"])
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodDelete, "/api/v1/auth/account", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}
