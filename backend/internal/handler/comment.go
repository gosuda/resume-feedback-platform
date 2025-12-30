package handler

import (
	"errors"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type CommentHandler struct {
	commentService *service.CommentService
}

func NewCommentHandler(commentService *service.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

type CreateCommentRequest struct {
	Content string `json:"content"`
}

type CommentResponse struct {
	ID        string `json:"id"`
	Content   string `json:"content"`
	CreatedAt string `json:"createdAt"`
}

func (h *CommentHandler) Create(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packageID, err := ParseUUID(c, "packageId")
	if err != nil {
		return err
	}

	paragraphID, err := ParseUUID(c, "paragraphId")
	if err != nil {
		return err
	}

	var req CreateCommentRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	v := NewValidator()
	v.MinLength("content", req.Content, 20, "Comment must be at least 20 characters")
	if err := v.Validate(c); err != nil {
		return err
	}

	comment, err := h.commentService.Create(
		c.Request().Context(),
		packageID,
		paragraphID,
		userID,
		req.Content,
		c.RealIP(),
		c.Request().UserAgent(),
	)
	if err != nil {
		if errors.Is(err, service.ErrCommentTooShort) {
			return BadRequest(c, "Comment must be at least 20 characters")
		}
		if errors.Is(err, service.ErrSelfComment) {
			return Forbidden(c, "Cannot comment on your own document")
		}
		if errors.Is(err, service.ErrPackageNotFound) {
			return NotFound(c, "Package not found")
		}
		return InternalError(c)
	}

	return Created(c, CommentResponse{
		ID:        comment.ID.String(),
		Content:   comment.Content,
		CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *CommentHandler) List(c echo.Context) error {
	paragraphID, err := ParseUUID(c, "paragraphId")
	if err != nil {
		return err
	}

	comments, err := h.commentService.GetByParagraphID(c.Request().Context(), paragraphID)
	if err != nil {
		return InternalError(c)
	}

	responses := make([]CommentResponse, len(comments))
	for i, comment := range comments {
		responses[i] = CommentResponse{
			ID:        comment.ID.String(),
			Content:   comment.Content,
			CreatedAt: comment.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return Success(c, map[string]interface{}{
		"comments": responses,
	})
}
