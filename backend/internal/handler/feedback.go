package handler

import (
	"errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type FeedbackHandler struct {
	feedbackService *service.FeedbackService
}

func NewFeedbackHandler(feedbackService *service.FeedbackService) *FeedbackHandler {
	return &FeedbackHandler{
		feedbackService: feedbackService,
	}
}

type CreateFeedbackRequest struct {
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId,omitempty"`
	Content    string `json:"content"`
}

type FeedbackResponse struct {
	ID         string `json:"id"`
	TargetType string `json:"targetType"`
	Content    string `json:"content"`
	CreatedAt  string `json:"createdAt"`
}

func (h *FeedbackHandler) Create(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packageID, err := ParseUUID(c, "packageId")
	if err != nil {
		return err
	}

	var req CreateFeedbackRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	v := NewValidator()
	v.MinLength("content", req.Content, 50, "Feedback must be at least 50 characters")
	v.OneOf("targetType", req.TargetType, []string{"resume", "cover_letter", "portfolio", "package"}, "Invalid target type")
	if err := v.Validate(c); err != nil {
		return err
	}

	var targetID *uuid.UUID
	if req.TargetID != "" {
		id, err := uuid.Parse(req.TargetID)
		if err != nil {
			return BadRequest(c, "Invalid target ID format")
		}
		targetID = &id
	}

	feedback, err := h.feedbackService.Create(
		c.Request().Context(),
		packageID,
		models.FeedbackTargetType(req.TargetType),
		targetID,
		userID,
		req.Content,
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		if errors.Is(err, service.ErrFeedbackTooShort) {
			return BadRequest(c, "Feedback must be at least 50 characters")
		}
		if errors.Is(err, service.ErrSelfFeedback) {
			return Forbidden(c, "Cannot give feedback on your own document")
		}
		if errors.Is(err, service.ErrPackageNotFound) {
			return NotFound(c, "Package not found")
		}
		if errors.Is(err, service.ErrInvalidTargetType) {
			return BadRequest(c, "Invalid target type")
		}
		return InternalError(c)
	}

	return Created(c, FeedbackResponse{
		ID:         feedback.ID.String(),
		TargetType: string(feedback.TargetType),
		Content:    feedback.Content,
		CreatedAt:  feedback.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *FeedbackHandler) List(c echo.Context) error {
	packageID, err := ParseUUID(c, "packageId")
	if err != nil {
		return err
	}

	targetType := c.QueryParam("targetType")

	var feedbacks []models.OverallFeedback
	var fetchErr error

	if targetType != "" {
		feedbacks, fetchErr = h.feedbackService.GetByPackageIDAndTargetType(
			c.Request().Context(),
			packageID,
			models.FeedbackTargetType(targetType),
		)
	} else {
		feedbacks, fetchErr = h.feedbackService.GetByPackageID(c.Request().Context(), packageID)
	}

	if fetchErr != nil {
		return InternalError(c)
	}

	responses := make([]FeedbackResponse, len(feedbacks))
	for i, fb := range feedbacks {
		responses[i] = FeedbackResponse{
			ID:         fb.ID.String(),
			TargetType: string(fb.TargetType),
			Content:    fb.Content,
			CreatedAt:  fb.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return Success(c, map[string]interface{}{
		"feedback": responses,
	})
}
