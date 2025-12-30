package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestProfileReceivedFeedback tests GET /profile/feedback/received
// Contract: Returns feedback received by the current user on their packages
// Response: { feedback: [...], comments: [...] }
func TestProfileReceivedFeedback(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/profile/feedback/received", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"feedback": []map[string]interface{}{
				{
					"id":          uuid.New().String(),
					"packageId":   uuid.New().String(),
					"targetType":  "package",
					"content":     "Great overall package!",
					"createdAt":   "2024-01-01T00:00:00Z",
					"packageTitle": "My Resume Package",
				},
			},
			"comments": []map[string]interface{}{
				{
					"id":            uuid.New().String(),
					"paragraphId":   uuid.New().String(),
					"content":       "This paragraph is well written.",
					"createdAt":     "2024-01-01T01:00:00Z",
					"packageTitle":  "My Resume Package",
					"documentType":  "resume",
				},
			},
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns received feedback and comments", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/profile/feedback/received", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		feedback, ok := response["feedback"].([]interface{})
		if !ok {
			t.Fatal("expected feedback array in response")
		}

		comments, ok := response["comments"].([]interface{})
		if !ok {
			t.Fatal("expected comments array in response")
		}

		if len(feedback) < 1 {
			t.Error("expected at least one feedback")
		}

		if len(comments) < 1 {
			t.Error("expected at least one comment")
		}

		// Verify package title is included for context
		if f, ok := feedback[0].(map[string]interface{}); ok {
			if _, exists := f["packageTitle"]; !exists {
				t.Error("feedback should include packageTitle for context")
			}
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/profile/feedback/received", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestProfileGivenFeedback tests GET /profile/feedback/given
// Contract: Returns feedback given by the current user to other packages
// Response: { feedback: [...], comments: [...] }
func TestProfileGivenFeedback(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.GET("/api/v1/profile/feedback/given", func(c echo.Context) error {
		return c.JSON(http.StatusOK, map[string]interface{}{
			"feedback": []map[string]interface{}{
				{
					"id":          uuid.New().String(),
					"packageId":   uuid.New().String(),
					"targetType":  "resume",
					"content":     "The resume could use more metrics.",
					"createdAt":   "2024-01-01T00:00:00Z",
					"packageTitle": "Other User's Package",
				},
			},
			"comments": []map[string]interface{}{
				{
					"id":            uuid.New().String(),
					"paragraphId":   uuid.New().String(),
					"content":       "Consider rephrasing this section.",
					"createdAt":     "2024-01-01T01:00:00Z",
					"packageTitle":  "Other User's Package",
					"documentType":  "cover_letter",
				},
			},
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns given feedback and comments", func(t *testing.T) {
		req, _ := testutil.MakeAuthRequest(http.MethodGet, "/api/v1/profile/feedback/given", nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		feedback, ok := response["feedback"].([]interface{})
		if !ok {
			t.Fatal("expected feedback array in response")
		}

		comments, ok := response["comments"].([]interface{})
		if !ok {
			t.Fatal("expected comments array in response")
		}

		if len(feedback) < 1 {
			t.Error("expected at least one feedback")
		}

		if len(comments) < 1 {
			t.Error("expected at least one comment")
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodGet, "/api/v1/profile/feedback/given", nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestReportCreate tests POST /reports
// Contract: Creates a report for content
// Request: { targetType: string, targetId: string, reason: string, description?: string }
// Response: 201 with created report
func TestReportCreate(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	e.POST("/api/v1/reports", func(c echo.Context) error {
		var req struct {
			TargetType  string `json:"targetType"`
			TargetID    string `json:"targetId"`
			Reason      string `json:"reason"`
			Description string `json:"description"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid request body",
			})
		}

		// Validate target type
		validTargetTypes := map[string]bool{
			"comment":          true,
			"overall_feedback": true,
		}
		if !validTargetTypes[req.TargetType] {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid target type",
			})
		}

		// Validate reason
		validReasons := map[string]bool{
			"spam":          true,
			"harassment":    true,
			"inappropriate": true,
			"personal_info": true,
			"other":         true,
		}
		if !validReasons[req.Reason] {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid report reason",
			})
		}

		// Validate target ID
		if _, err := uuid.Parse(req.TargetID); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Invalid target ID",
			})
		}

		return c.JSON(http.StatusCreated, map[string]interface{}{
			"id":          uuid.New().String(),
			"targetType":  req.TargetType,
			"targetId":    req.TargetID,
			"reason":      req.Reason,
			"description": req.Description,
			"status":      "pending",
			"createdAt":   "2024-01-01T00:00:00Z",
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	tests := []struct {
		name       string
		body       map[string]interface{}
		wantStatus int
	}{
		{
			name: "successful report for comment",
			body: map[string]interface{}{
				"targetType":  "comment",
				"targetId":    uuid.New().String(),
				"reason":      "spam",
				"description": "This comment is spam advertising.",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "successful report for feedback",
			body: map[string]interface{}{
				"targetType":  "overall_feedback",
				"targetId":    uuid.New().String(),
				"reason":      "harassment",
				"description": "This feedback contains harassment.",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "report without description",
			body: map[string]interface{}{
				"targetType": "comment",
				"targetId":   uuid.New().String(),
				"reason":     "inappropriate",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "invalid target type",
			body: map[string]interface{}{
				"targetType": "invalid",
				"targetId":   uuid.New().String(),
				"reason":     "spam",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid reason",
			body: map[string]interface{}{
				"targetType": "comment",
				"targetId":   uuid.New().String(),
				"reason":     "invalid_reason",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name: "invalid target ID",
			body: map[string]interface{}{
				"targetType": "comment",
				"targetId":   "not-a-uuid",
				"reason":     "spam",
			},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := testutil.MakeAuthRequest(http.MethodPost, "/api/v1/reports", tt.body, token)
			rec := httptest.NewRecorder()
			e.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("expected status %d, got %d: %s", tt.wantStatus, rec.Code, rec.Body.String())
			}

			if tt.wantStatus == http.StatusCreated {
				var response map[string]interface{}
				testutil.ParseResponse(rec, &response)

				if response["status"] != "pending" {
					t.Error("new reports should have 'pending' status")
				}
			}
		})
	}

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		req, _ := testutil.MakeRequest(http.MethodPost, "/api/v1/reports", map[string]interface{}{
			"targetType": "comment",
			"targetId":   uuid.New().String(),
			"reason":     "spam",
		})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}
