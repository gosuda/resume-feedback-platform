package handler

import (
	"errors"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type ReportHandler struct {
	reportService *service.ReportService
}

func NewReportHandler(reportService *service.ReportService) *ReportHandler {
	return &ReportHandler{
		reportService: reportService,
	}
}

type CreateReportRequest struct {
	TargetType  string `json:"targetType"`
	TargetID    string `json:"targetId"`
	Reason      string `json:"reason"`
	Description string `json:"description,omitempty"`
}

type ReportResponse struct {
	ID         string `json:"id"`
	TargetType string `json:"targetType"`
	TargetID   string `json:"targetId"`
	Reason     string `json:"reason"`
	Status     string `json:"status"`
	CreatedAt  string `json:"createdAt"`
}

func (h *ReportHandler) Create(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	var req CreateReportRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	v := NewValidator()
	v.Required("targetType", req.TargetType, "Target type is required")
	v.Required("targetId", req.TargetID, "Target ID is required")
	v.Required("reason", req.Reason, "Reason is required")
	v.OneOf("targetType", req.TargetType, []string{"comment", "overall_feedback"}, "Invalid target type")
	v.OneOf("reason", req.Reason, []string{"spam", "harassment", "inappropriate", "personal_info", "other"}, "Invalid reason")
	if req.Reason == "other" {
		v.Required("description", req.Description, "Description is required for 'other' reason")
	}
	if err := v.Validate(c); err != nil {
		return err
	}

	targetID, err := uuid.Parse(req.TargetID)
	if err != nil {
		return BadRequest(c, "Invalid target ID format")
	}

	report, err := h.reportService.Create(
		c.Request().Context(),
		userID,
		models.ReportTargetType(req.TargetType),
		targetID,
		models.ReportReason(req.Reason),
		req.Description,
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		if errors.Is(err, service.ErrInvalidReportTarget) {
			return BadRequest(c, "Invalid report target type")
		}
		if errors.Is(err, service.ErrInvalidReportReason) {
			return BadRequest(c, "Invalid report reason")
		}
		if errors.Is(err, service.ErrAlreadyReported) {
			return Conflict(c, "You have already reported this content")
		}
		if errors.Is(err, service.ErrSelfReport) {
			return Forbidden(c, "Cannot report your own content")
		}
		if errors.Is(err, service.ErrCommentNotFound) {
			return NotFound(c, "Comment not found")
		}
		if errors.Is(err, service.ErrFeedbackNotFound) {
			return NotFound(c, "Feedback not found")
		}
		return InternalError(c)
	}

	return Created(c, ReportResponse{
		ID:         report.ID.String(),
		TargetType: string(report.TargetType),
		TargetID:   report.TargetID.String(),
		Reason:     string(report.Reason),
		Status:     string(report.Status),
		CreatedAt:  report.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}
