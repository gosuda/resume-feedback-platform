package handler

import (
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type FeedHandler struct {
	feedService *service.FeedService
}

func NewFeedHandler(feedService *service.FeedService) *FeedHandler {
	return &FeedHandler{
		feedService: feedService,
	}
}

type FeedItemResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title,omitempty"`
	HasResume      bool   `json:"hasResume"`
	HasCoverLetter bool   `json:"hasCoverLetter"`
	HasPortfolio   bool   `json:"hasPortfolio"`
	CreatedAt      string `json:"createdAt"`
}

type FeedResponse struct {
	Items      []FeedItemResponse `json:"items"`
	NextCursor *string            `json:"nextCursor"`
}

func (h *FeedHandler) GetFeed(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	cursor := c.QueryParam("cursor")
	limitStr := c.QueryParam("limit")

	limit := 20
	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 && l <= 50 {
			limit = l
		}
	}

	result, err := h.feedService.GetFeed(c.Request().Context(), userID, limit, cursor)
	if err != nil {
		return InternalError(c)
	}

	items := make([]FeedItemResponse, len(result.Items))
	for i, item := range result.Items {
		items[i] = FeedItemResponse{
			ID:             item.Package.ID.String(),
			Title:          item.Package.Title,
			HasResume:      item.HasResume,
			HasCoverLetter: item.HasCoverLetter,
			HasPortfolio:   item.HasPortfolio,
			CreatedAt:      item.Package.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	response := FeedResponse{
		Items: items,
	}
	if result.NextCursor != "" {
		response.NextCursor = &result.NextCursor
	}

	return Success(c, response)
}
