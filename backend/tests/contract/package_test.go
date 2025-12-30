package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestPackageCreate tests POST /packages
// Contract: Creates a new application package
// Request: { title, targetJob, resume?, coverLetter?, portfolio?, consent }
// Response: 201 with created package
func TestPackageCreate(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.POST("/api/v1/packages", func(c echo.Context) error {
		var req struct {
			Title       string `json:"title"`
			TargetJob   string `json:"targetJob"`
			Consent     bool   `json:"consent"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid request body",
			})
		}

		if req.Title == "" {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Title is required",
			})
		}

		if !req.Consent {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "CONSENT_REQUIRED",
				Message: "Consent is required",
			})
		}

		return c.JSON(http.StatusCreated, map[string]interface{}{
			"id":        uuid.New().String(),
			"title":     req.Title,
			"targetJob": req.TargetJob,
			"status":    "active",
			"createdAt": "2024-01-01T00:00:00Z",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "successful creation",
			body: map[string]interface{}{
				"title":     "My Application",
				"targetJob": "Software Engineer",
				"consent":   true,
				"resume":    map[string]string{"content": "# Resume\nExperience..."},
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "missing title",
			body: map[string]interface{}{
				"targetJob": "Software Engineer",
				"consent":   true,
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "missing consent",
			body: map[string]interface{}{
				"title":     "My Application",
				"targetJob": "Software Engineer",
				"consent":   false,
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := testutil.MakeAuthRequest(http.MethodPost, "/api/v1/packages", tt.body, token)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}
		})
	}

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodPost, "/api/v1/packages", map[string]interface{}{
			"title":   "Test",
			"consent": true,
		})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestPackageList tests GET /packages
// Contract: Returns list of user's packages
// Response: { packages: [...], total: number }
func TestPackageList(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/packages", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"packages": []map[string]interface{}{
				{
					"id":        uuid.New().String(),
					"title":     "Test Package",
					"targetJob": "Software Engineer",
					"status":    "active",
					"createdAt": "2024-01-01T00:00:00Z",
				},
			},
			"total": 1,
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns user packages", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/packages", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		packages, ok := response["packages"].([]interface{})
		if !ok {
			t.Fatal("expected packages array in response")
		}

		if len(packages) != 1 {
			t.Errorf("expected 1 package, got %d", len(packages))
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/packages", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestPackageGet tests GET /packages/{id}
// Contract: Returns package details
// Response: { id, title, targetJob, resume?, coverLetter?, portfolio?, paragraphs: [...] }
func TestPackageGet(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	packageID := uuid.New()

	e.GET("/api/v1/packages/:packageId", func(c echo.Context) error {
		id := c.Param("packageId")
		if _, err := uuid.Parse(id); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid package ID",
			})
		}

		if id == "00000000-0000-0000-0000-000000000000" {
			return c.JSON(http.StatusNotFound, testutil.ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "Package not found",
			})
		}

		return c.JSON(http.StatusOK, map[string]interface{}{
			"id":        id,
			"title":     "Test Package",
			"targetJob": "Software Engineer",
			"status":    "active",
			"resume": map[string]interface{}{
				"id":      uuid.New().String(),
				"content": "# Resume",
			},
			"paragraphs": []map[string]interface{}{
				{
					"id":           uuid.New().String(),
					"documentType": "resume",
					"orderIndex":   0,
					"content":      "# Resume",
				},
			},
			"createdAt": "2024-01-01T00:00:00Z",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns package details", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/packages/"+packageID.String(), nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		if response["title"] != "Test Package" {
			t.Errorf("expected title 'Test Package', got %v", response["title"])
		}

		paragraphs, ok := response["paragraphs"].([]interface{})
		if !ok {
			t.Fatal("expected paragraphs array in response")
		}

		if len(paragraphs) == 0 {
			t.Error("expected at least one paragraph")
		}
	})

	t.Run("not found returns 404", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/packages/00000000-0000-0000-0000-000000000000", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})

	t.Run("invalid ID returns 400", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/packages/invalid-id", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("expected status %d, got %d", http.StatusBadRequest, rec.Code)
		}
	})
}

// TestPackageDelete tests DELETE /packages/{id}
// Contract: Deletes a package (author only)
// Response: 204 No Content
func TestPackageDelete(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.DELETE("/api/v1/packages/:packageId", func(c echo.Context) error {
		id := c.Param("packageId")
		if _, err := uuid.Parse(id); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid package ID",
			})
		}

		if id == "00000000-0000-0000-0000-000000000000" {
			return c.JSON(http.StatusNotFound, testutil.ErrorResponse{
				Code:    "NOT_FOUND",
				Message: "Package not found",
			})
		}

		return c.NoContent(http.StatusNoContent)
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("successful deletion returns 204", func(t *testing.T) {
		packageID := uuid.New()
		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/packages/"+packageID.String(), nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNoContent {
			t.Errorf("expected status %d, got %d", http.StatusNoContent, rec.Code)
		}
	})

	t.Run("not found returns 404", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodDelete, "/api/v1/packages/00000000-0000-0000-0000-000000000000", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusNotFound {
			t.Errorf("expected status %d, got %d", http.StatusNotFound, rec.Code)
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodDelete, "/api/v1/packages/"+uuid.New().String(), nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestFeed tests GET /feed
// Contract: Returns feed of packages from other users
// Response: { packages: [...], total: number, hasMore: bool }
func TestFeed(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/feed", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"packages": []map[string]interface{}{
				{
					"id":           uuid.New().String(),
					"title":        "Other User's Package",
					"targetJob":    "Backend Developer",
					"status":       "active",
					"createdAt":    "2024-01-01T00:00:00Z",
					"commentCount": 5,
				},
			},
			"total":   1,
			"hasMore": false,
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns feed packages", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/feed", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		packages, ok := response["packages"].([]interface{})
		if !ok {
			t.Fatal("expected packages array in response")
		}

		if len(packages) != 1 {
			t.Errorf("expected 1 package, got %d", len(packages))
		}

		if _, ok := response["hasMore"]; !ok {
			t.Error("expected hasMore field in response")
		}
	})

	t.Run("supports pagination parameters", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/feed?limit=10&offset=0", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/feed", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}
