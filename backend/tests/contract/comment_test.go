package contract

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/tests/testutil"
)

// TestCommentCreate tests POST /packages/{packageId}/paragraphs/{paragraphId}/comments
// Contract: Creates a comment on a paragraph
// Request: { content: string }
// Response: 201 with created comment (without authorId for anonymity)
func TestCommentCreate(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	packageID := uuid.New()
	paragraphID := uuid.New()

	e.POST("/api/v1/packages/:packageId/paragraphs/:paragraphId/comments", func(c echo.Context) error {
		var req struct {
			Content string `json:"content"`
		}
		if err := c.Bind(&req); err != nil {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "BAD_REQUEST",
				Message: "Invalid request body",
			})
		}

		if len(req.Content) < 20 {
			return c.JSON(http.StatusBadRequest, testutil.ErrorResponse{
				Code:    "VALIDATION_ERROR",
				Message: "Comment must be at least 20 characters",
			})
		}

		// Response should NOT include authorId (anonymity)
		return c.JSON(http.StatusCreated, map[string]interface{}{
			"id":          uuid.New().String(),
			"paragraphId": c.Param("paragraphId"),
			"content":     req.Content,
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
			name: "successful comment creation",
			body: map[string]interface{}{
				"content": "This is a helpful comment with enough characters to pass validation.",
			},
			wantStatus: http.StatusCreated,
		},
		{
			name: "comment too short",
			body: map[string]interface{}{
				"content": "Too short",
			},
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "empty body",
			body:       map[string]interface{}{},
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := "/api/v1/packages/" + packageID.String() + "/paragraphs/" + paragraphID.String() + "/comments"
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

				if response["content"] != tt.body["content"] {
					t.Errorf("expected content to match")
				}
			}
		})
	}

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/paragraphs/" + paragraphID.String() + "/comments"
		req, _ := testutil.MakeRequest(http.MethodPost, path, map[string]interface{}{
			"content": "This is a helpful comment with enough characters.",
		})
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}

// TestCommentList tests GET /packages/{packageId}/paragraphs/{paragraphId}/comments
// Contract: Returns list of comments for a paragraph
// Response: { comments: [...] } - without authorId for anonymity
func TestCommentList(t *testing.T) {
	ts := testutil.NewTestServer()
	e := ts.Echo
	authMiddleware := ts.AuthMiddleware()

	packageID := uuid.New()
	paragraphID := uuid.New()

	e.GET("/api/v1/packages/:packageId/paragraphs/:paragraphId/comments", func(c echo.Context) error {
		// Response should NOT include authorId (anonymity)
		return c.JSON(http.StatusOK, map[string]interface{}{
			"comments": []map[string]interface{}{
				{
					"id":          uuid.New().String(),
					"paragraphId": c.Param("paragraphId"),
					"content":     "This is a helpful feedback comment.",
					"createdAt":   "2024-01-01T00:00:00Z",
				},
				{
					"id":          uuid.New().String(),
					"paragraphId": c.Param("paragraphId"),
					"content":     "Another insightful comment here.",
					"createdAt":   "2024-01-01T01:00:00Z",
				},
			},
		})
	}, authMiddleware.Authenticate())

	token, _ := ts.GenerateTestToken(testutil.TestUserID())

	t.Run("returns comments without authorId", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/paragraphs/" + paragraphID.String() + "/comments"
		req, _ := testutil.MakeAuthRequest(http.MethodGet, path, nil, token)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusOK {
			t.Errorf("expected status %d, got %d", http.StatusOK, rec.Code)
		}

		var response map[string]interface{}
		testutil.ParseResponse(rec, &response)

		comments, ok := response["comments"].([]interface{})
		if !ok {
			t.Fatal("expected comments array in response")
		}

		if len(comments) != 2 {
			t.Errorf("expected 2 comments, got %d", len(comments))
		}

		// Verify anonymity
		for _, c := range comments {
			comment := c.(map[string]interface{})
			if _, exists := comment["authorId"]; exists {
				t.Error("comments should not include authorId for anonymity")
			}
		}
	})

	t.Run("unauthenticated returns 401", func(t *testing.T) {
		path := "/api/v1/packages/" + packageID.String() + "/paragraphs/" + paragraphID.String() + "/comments"
		req, _ := testutil.MakeRequest(http.MethodGet, path, nil)
		rec := httptest.NewRecorder()
		e.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("expected status %d, got %d", http.StatusUnauthorized, rec.Code)
		}
	})
}
