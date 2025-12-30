package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestFeedbackCreate tests POST /packages/{packageId}/feedback
// Contract: Creates overall feedback for a package
// Request: { targetType: string, targetId?: string, content: string }
// Response: 201 with created feedback (without authorId for anonymity)
func TestFeedbackCreate(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	packageID := uuid.New()

	e.POST("/api/v1/packages/:packageId/feedback", func(c echo.Context) error {
		var req struct {
			TargetType string  `json:"targetType"`
			TargetID   *string `json:"targetId,omitempty"`
			Content    string  `json:"content"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid request body",
			})
		}

		// Validate target type
		validTypes := map[string]bool{
			"resume":       true,
			"cover_letter": true,
			"portfolio":    true,
			"package":      true,
		}
		if !validTypes[req.TargetType] {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid target type",
			})
		}

		if len(req.Content) < 50 {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Feedback must be at least 50 characters",
			})
		}

		// Response should NOT include authorId (anonymity)
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"id":         uuid.New().String(),
			"packageId":  c.Param("packageId"),
			"targetType": req.TargetType,
			"targetId":   req.TargetID,
			"content":    req.Content,
			"createdAt":  "2024-01-01T00:00:00Z",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "successful package feedback",
			body: map[string]interface{}{
				"targetType": "package",
				"content":    "This is excellent overall feedback for the package. The materials are well-organized and professional.",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "successful resume feedback",
			body: map[string]interface{}{
				"targetType": "resume",
				"targetId":   uuid.New().String(),
				"content":    "The resume is well-structured but could use more quantifiable achievements. Consider adding metrics.",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "feedback too short",
			body: map[string]interface{}{
				"targetType": "package",
				"content":    "Too short feedback",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid target type",
			body: map[string]interface{}{
				"targetType": "invalid",
				"content":    "This is excellent overall feedback for the package. The materials are well-organized and professional.",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/packages/" + packageID.String() + "/feedback"
			req, _ := testutil.MakeAuthRequest(http.MethodPost, path, tt.body, token)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var response map[string]interface{}
				testutil.ParseResponse(rec, &response)

				// Verify anonymity - authorId should NOT be in response
				if _, exists := response["authorId"]; exists {
					t.Error("response should not include authorId for anonymity")
				}
			}
		})
	}

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/feedback"
		req, _ := testutil.MakeRequest(http.MethodPost, path, map[string]interface{}{
			"targetType": "package",
			"content":    "This is excellent overall feedback for the package. The materials are well-organized.",
		})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestFeedbackList tests GET /packages/{packageId}/feedback
// Contract: Returns list of feedback for a package
// Response: { feedback: [...] } - without authorId for anonymity
func TestFeedbackList(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	packageID := uuid.New()

	e.GET("/api/v1/packages/:packageId/feedback", func(c echo.Context) error {
		// Response should NOT include authorId (anonymity)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"feedback": []map[string]interface{}{
				{
					"id":         uuid.New().String(),
					"packageId":  c.Param("packageId"),
					"targetType": "package",
					"content":    "Great overall package! Well organized and professional.",
					"createdAt":  "2024-01-01T00:00:00Z",
				},
				{
					"id":         uuid.New().String(),
					"packageId":  c.Param("packageId"),
					"targetType": "resume",
					"targetId":   uuid.New().String(),
					"content":    "The resume could use more quantifiable achievements.",
					"createdAt":  "2024-01-01T01:00:00Z",
				},
			},
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns feedback without authorId", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/feedback"
		req, _ := testutil.MakeAuthRequest(http.MethodGet, path, nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		feedbackList, ok := response["feedback"].([]interface{})
		if !ok {
			t.Fatal("expected feedback array in response")
		}

		if len(feedbackList) != 2 {
			t.Errorf("expected 2 feedback items, got %d", len(feedbackList))
		}

		// Verify anonymity
		for _, f := range feedbackList {
			feedback := f.(map[string]interface{})
			if _, exists := feedback["authorId"]; exists {
				t.Error("feedback should not include authorId for anonymity")
			}
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/feedback"
		req, _ := testutil.MakeRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}
