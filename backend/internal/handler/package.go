package handler

import (
	"errors"

	"github.com/labstack/echo/v4"
	"github.com/resume-feedback-platform/backend/internal/middleware"
	"github.com/resume-feedback-platform/backend/internal/service"
)

type PackageHandler struct {
	packageService *service.PackageService
	commentService *service.CommentService
}

func NewPackageHandler(packageService *service.PackageService, commentService *service.CommentService) *PackageHandler {
	return &PackageHandler{
		packageService: packageService,
		commentService: commentService,
	}
}

type CreatePackageRequest struct {
	Title       string                   `json:"title"`
	Resume      *DocumentRequest         `json:"resume,omitempty"`
	CoverLetter *DocumentRequest         `json:"coverLetter,omitempty"`
	Portfolio   *PortfolioRequest        `json:"portfolio,omitempty"`
	Consents    CreatePackageConsentsReq `json:"consents"`
}

type DocumentRequest struct {
	Content string `json:"content"`
}

type PortfolioRequest struct {
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

type CreatePackageConsentsReq struct {
	TermsOfService       bool `json:"termsOfService"`
	PrivacyPolicy        bool `json:"privacyPolicy"`
	ThirdPartyDisclosure bool `json:"thirdPartyDisclosure"`
}

type PackageResponse struct {
	ID        string `json:"id"`
	Title     string `json:"title,omitempty"`
	Status    string `json:"status"`
	CreatedAt string `json:"createdAt"`
	ExpiresAt string `json:"expiresAt"`
}

type PackageSummaryResponse struct {
	ID             string `json:"id"`
	Title          string `json:"title,omitempty"`
	HasResume      bool   `json:"hasResume"`
	HasCoverLetter bool   `json:"hasCoverLetter"`
	HasPortfolio   bool   `json:"hasPortfolio"`
	CommentCount   int    `json:"commentCount"`
	FeedbackCount  int    `json:"feedbackCount"`
	CreatedAt      string `json:"createdAt"`
	ExpiresAt      string `json:"expiresAt"`
}

type PackageDetailResponse struct {
	ID          string             `json:"id"`
	Title       string             `json:"title,omitempty"`
	Resume      *DocumentResponse  `json:"resume,omitempty"`
	CoverLetter *DocumentResponse  `json:"coverLetter,omitempty"`
	Portfolio   *PortfolioResponse `json:"portfolio,omitempty"`
	CreatedAt   string             `json:"createdAt"`
	ExpiresAt   string             `json:"expiresAt"`
	IsOwner     bool               `json:"isOwner"`
}

type DocumentResponse struct {
	ID         string              `json:"id"`
	Paragraphs []ParagraphResponse `json:"paragraphs"`
}

type ParagraphResponse struct {
	ID           string `json:"id"`
	OrderIndex   int    `json:"orderIndex"`
	Content      string `json:"content"`
	CommentCount int    `json:"commentCount"`
}

type PortfolioResponse struct {
	ID          string `json:"id"`
	URL         string `json:"url"`
	Description string `json:"description,omitempty"`
}

func (h *PackageHandler) Create(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	var req CreatePackageRequest
	if err := BindAndValidate(c, &req); err != nil {
		return err
	}

	v := NewValidator()
	if req.Title != "" {
		v.MaxLength("title", req.Title, 200, "Title must be at most 200 characters")
	}
	if req.Portfolio != nil && req.Portfolio.URL != "" {
		v.URL("portfolio.url", req.Portfolio.URL, "Invalid portfolio URL")
	}
	if err := v.Validate(c); err != nil {
		return err
	}

	input := service.CreatePackageInput{
		Title:     req.Title,
		IPAddress: c.RealIP(),
		Consents: service.ConsentsInput{
			TermsOfService:       req.Consents.TermsOfService,
			PrivacyPolicy:        req.Consents.PrivacyPolicy,
			ThirdPartyDisclosure: req.Consents.ThirdPartyDisclosure,
		},
	}

	if req.Resume != nil {
		input.Resume = &service.DocumentInput{Content: req.Resume.Content}
	}
	if req.CoverLetter != nil {
		input.CoverLetter = &service.DocumentInput{Content: req.CoverLetter.Content}
	}
	if req.Portfolio != nil {
		input.Portfolio = &service.PortfolioInput{
			URL:         req.Portfolio.URL,
			Description: req.Portfolio.Description,
		}
	}

	pkg, err := h.packageService.Create(c.Request().Context(), userID, input, c.Request().UserAgent())
	if err != nil {
		if errors.Is(err, service.ErrNoDocumentProvided) {
			return BadRequest(c, "At least one document is required")
		}
		if errors.Is(err, service.ErrConsentRequired) {
			return BadRequest(c, "All consents must be accepted")
		}
		if errors.Is(err, service.ErrPackageLimitExceeded) {
			return LimitExceeded(c, "Maximum 5 active packages allowed")
		}
		return InternalError(c)
	}

	return Created(c, PackageResponse{
		ID:        pkg.ID.String(),
		Title:     pkg.Title,
		Status:    string(pkg.Status),
		CreatedAt: pkg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		ExpiresAt: pkg.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
	})
}

func (h *PackageHandler) List(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packages, err := h.packageService.GetByUserID(c.Request().Context(), userID)
	if err != nil {
		return InternalError(c)
	}

	summaries := make([]PackageSummaryResponse, len(packages))
	for i, pkg := range packages {
		summaries[i] = PackageSummaryResponse{
			ID:             pkg.ID.String(),
			Title:          pkg.Title,
			HasResume:      pkg.Resume != nil,
			HasCoverLetter: pkg.CoverLetter != nil,
			HasPortfolio:   pkg.Portfolio != nil,
			CommentCount:   0,
			FeedbackCount:  0,
			CreatedAt:      pkg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
			ExpiresAt:      pkg.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		}
	}

	return Success(c, map[string]interface{}{
		"packages": summaries,
		"count":    len(summaries),
	})
}

func (h *PackageHandler) Get(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packageID, err := ParseUUID(c, "packageId")
	if err != nil {
		return err
	}

	pkg, err := h.packageService.GetByID(c.Request().Context(), packageID)
	if err != nil {
		if errors.Is(err, service.ErrPackageNotFound) {
			return NotFound(c, "Package not found")
		}
		return InternalError(c)
	}

	isOwner := pkg.UserID == userID

	response := PackageDetailResponse{
		ID:        pkg.ID.String(),
		Title:     pkg.Title,
		CreatedAt: pkg.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		ExpiresAt: pkg.ExpiresAt.Format("2006-01-02T15:04:05Z07:00"),
		IsOwner:   isOwner,
	}

	if pkg.Resume != nil {
		paragraphs, _ := h.packageService.GetParagraphs(c.Request().Context(), "resume", pkg.Resume.ID)
		paraResponses := make([]ParagraphResponse, len(paragraphs))
		for i, p := range paragraphs {
			commentCount, _ := h.commentService.CountByParagraphID(c.Request().Context(), p.ID)
			paraResponses[i] = ParagraphResponse{
				ID:           p.ID.String(),
				OrderIndex:   p.OrderIndex,
				Content:      p.Content,
				CommentCount: int(commentCount),
			}
		}
		response.Resume = &DocumentResponse{
			ID:         pkg.Resume.ID.String(),
			Paragraphs: paraResponses,
		}
	}

	if pkg.CoverLetter != nil {
		paragraphs, _ := h.packageService.GetParagraphs(c.Request().Context(), "cover_letter", pkg.CoverLetter.ID)
		paraResponses := make([]ParagraphResponse, len(paragraphs))
		for i, p := range paragraphs {
			commentCount, _ := h.commentService.CountByParagraphID(c.Request().Context(), p.ID)
			paraResponses[i] = ParagraphResponse{
				ID:           p.ID.String(),
				OrderIndex:   p.OrderIndex,
				Content:      p.Content,
				CommentCount: int(commentCount),
			}
		}
		response.CoverLetter = &DocumentResponse{
			ID:         pkg.CoverLetter.ID.String(),
			Paragraphs: paraResponses,
		}
	}

	if pkg.Portfolio != nil {
		response.Portfolio = &PortfolioResponse{
			ID:          pkg.Portfolio.ID.String(),
			URL:         pkg.Portfolio.URL,
			Description: pkg.Portfolio.Description,
		}
	}

	return Success(c, response)
}

func (h *PackageHandler) Delete(c echo.Context) error {
	userID := middleware.MustGetUserID(c)

	packageID, err := ParseUUID(c, "packageId")
	if err != nil {
		return err
	}

	if err := h.packageService.Delete(c.Request().Context(), userID, packageID, c.RealIP(), c.Request().UserAgent()); err != nil {
		if errors.Is(err, service.ErrPackageNotFound) {
			return NotFound(c, "Package not found")
		}
		if errors.Is(err, service.ErrForbidden) {
			return Forbidden(c, "Cannot delete another user's package")
		}
		return InternalError(c)
	}

	return NoContent(c)
}
