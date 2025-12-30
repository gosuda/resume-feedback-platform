package handler

import (
	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type ProfileHandler struct {
	packageService  *service.PackageService
	commentService  *service.CommentService
	feedbackService *service.FeedbackService
}

func NewProfileHandler(
	packageService *service.PackageService,
	commentService *service.CommentService,
	feedbackService *service.FeedbackService,
) *ProfileHandler {
	return &ProfileHandler{
		packageService:  packageService,
		commentService:  commentService,
		feedbackService: feedbackService,
	}
}

type ReceivedFeedbackResponse struct {
	PackageID    string             `json:"packageId"`
	PackageTitle string             `json:"packageTitle,omitempty"`
	Comments     []CommentResponse  `json:"comments"`
	Feedback     []FeedbackResponse `json:"feedback"`
}

type GivenFeedbackResponse struct {
	Comments []GivenCommentResponse  `json:"comments"`
	Feedback []GivenFeedbackItem     `json:"feedback"`
}

type GivenCommentResponse struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

type GivenFeedbackItem struct {
	ID         string `json:"id"`
	TargetType string `json:"targetType"`
	Content    string `json:"content"`
	CreatedAt  string `json:"createdAt"`
}

func (h *ProfileHandler) GetReceivedFeedback(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packages, err := h.packageService.GetByUserIDWithFeedback(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	responses := make([]ReceivedFeedbackResponse, 0, len(packages))
	for _, pkg := range packages {
		resp := ReceivedFeedbackResponse{
			PackageID:    pkg.ID.String(),
			PackageTitle: pkg.Title,
			Comments:     make([]CommentResponse, 0),
			Feedback:     make([]FeedbackResponse, 0),
		}

		comments, _ := h.commentService.GetByPackageID(c.Request().Context(), pkg.ID)
		for _, comment := range comments {
			resp.Comments = append(resp.Comments, CommentResponse{
				ID:        comment.ID.String(),
				Content:   comment.Content,
				CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		feedback, _ := h.feedbackService.GetByPackageID(c.Request().Context(), pkg.ID)
		for _, fb := range feedback {
			resp.Feedback = append(resp.Feedback, FeedbackResponse{
				ID:         fb.ID.String(),
				TargetType: string(fb.TargetType),
				Content:    fb.Content,
				CreatedAt:  fb.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			})
		}

		if len(resp.Comments) > 0 || len(resp.Feedback) > 0 {
			responses = append(responses, resp)
		}
	}

	return Success(c, map[string]interface{}{
		"packages": responses,
	})
}

func (h *ProfileHandler) GetGivenFeedback(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	comments, err := h.commentService.GetByAuthorID(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	feedback, err := h.feedbackService.GetByAuthorID(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	commentResponses := make([]GivenCommentResponse, len(comments))
	for i, comment := range comments {
		commentResponses[i] = GivenCommentResponse{
			ID:        comment.ID.String(),
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	feedbackResponses := make([]GivenFeedbackItem, len(feedback))
	for i, fb := range feedback {
		feedbackResponses[i] = GivenFeedbackItem{
			ID:         fb.ID.String(),
			TargetType: string(fb.TargetType),
			Content:    fb.Content,
			CreatedAt:  fb.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return Success(c, GivenFeedbackResponse{
		Comments: commentResponses,
		Feedback: feedbackResponses,
	})
}
