package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
	"github.com/resume-feedback-platform/backend/pkg/markdown"
)

const (
	MaxActivePackages  = 5
	ConsentVersion     = "1.0"
)

var (
	ErrPackageNotFound      = errors.New("package not found")
	ErrPackageLimitExceeded = errors.New("maximum active packages limit exceeded")
	ErrNoDocumentProvided   = errors.New("at least one document (resume, cover letter, or portfolio) is required")
	ErrConsentRequired      = errors.New("all consents are required")
	ErrForbidden            = errors.New("access denied")
)

type CreatePackageInput struct {
	Title       string
	Resume      *DocumentInput
	CoverLetter *DocumentInput
	Portfolio   *PortfolioInput
	Consents    ConsentsInput
	IPAddress   string
}

type DocumentInput struct {
	Content string
}

type PortfolioInput struct {
	URL         string
	Description string
}

type ConsentsInput struct {
	TermsOfService       bool
	PrivacyPolicy        bool
	ThirdPartyDisclosure bool
}

func (c ConsentsInput) AllAccepted() bool {
	return c.TermsOfService && c.PrivacyPolicy && c.ThirdPartyDisclosure
}

type PackageService struct {
	packageRepo *repository.PackageRepository
	consentRepo *repository.ConsentRepository
	auditSvc    *AuditService
}

func NewPackageService(
	packageRepo *repository.PackageRepository,
	consentRepo *repository.ConsentRepository,
	auditSvc *AuditService,
) *PackageService {
	return &PackageService{
		packageRepo: packageRepo,
		consentRepo: consentRepo,
		auditSvc:    auditSvc,
	}
}

func (s *PackageService) Create(ctx context.Context, userID uuid.UUID, input CreatePackageInput, userAgent string) (*models.ApplicationPackage, error) {
	if input.Resume == nil && input.CoverLetter == nil && input.Portfolio == nil {
		return nil, ErrNoDocumentProvided
	}

	if !input.Consents.AllAccepted() {
		return nil, ErrConsentRequired
	}

	count, err := s.packageRepo.CountActiveByUserID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if count >= MaxActivePackages {
		return nil, ErrPackageLimitExceeded
	}

	pkg := models.NewApplicationPackage(userID, input.Title)

	var resume *models.Resume
	var coverLetter *models.CoverLetter
	var portfolio *models.Portfolio
	var paragraphs []models.Paragraph

	if input.Resume != nil && input.Resume.Content != "" {
		resume = models.NewResume(pkg.ID, input.Resume.Content)
		parsed := markdown.ParseParagraphs(input.Resume.Content)
		for _, p := range parsed {
			paragraphs = append(paragraphs, *models.NewParagraph(
				models.DocumentTypeResume,
				resume.ID,
				p.Index,
				p.Content,
			))
		}
	}

	if input.CoverLetter != nil && input.CoverLetter.Content != "" {
		coverLetter = models.NewCoverLetter(pkg.ID, input.CoverLetter.Content)
		parsed := markdown.ParseParagraphs(input.CoverLetter.Content)
		for _, p := range parsed {
			paragraphs = append(paragraphs, *models.NewParagraph(
				models.DocumentTypeCoverLetter,
				coverLetter.ID,
				p.Index,
				p.Content,
			))
		}
	}

	if input.Portfolio != nil && input.Portfolio.URL != "" {
		portfolio = models.NewPortfolio(pkg.ID, input.Portfolio.URL, input.Portfolio.Description)
	}

	if err := s.packageRepo.CreateWithDocuments(ctx, pkg, resume, coverLetter, portfolio, paragraphs); err != nil {
		return nil, err
	}

	consents := []models.ConsentRecord{
		*models.NewConsentRecord(userID, pkg.ID, models.ConsentTypeTermsOfService, ConsentVersion, input.IPAddress),
		*models.NewConsentRecord(userID, pkg.ID, models.ConsentTypePrivacyPolicy, ConsentVersion, input.IPAddress),
		*models.NewConsentRecord(userID, pkg.ID, models.ConsentTypeThirdPartyDisclosure, ConsentVersion, input.IPAddress),
	}
	if err := s.consentRepo.CreateBatch(ctx, consents); err != nil {
		return nil, err
	}

	_ = s.auditSvc.LogPackageCreated(ctx, userID, pkg.ID, input.IPAddress, userAgent)

	pkg.Resume = resume
	pkg.CoverLetter = coverLetter
	pkg.Portfolio = portfolio

	return pkg, nil
}

func (s *PackageService) GetByID(ctx context.Context, id uuid.UUID) (*models.ApplicationPackage, error) {
	pkg, err := s.packageRepo.FindByIDWithDocuments(ctx, id)
	if err != nil {
		if errors.Is(err, repository.ErrPackageNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	return pkg, nil
}

func (s *PackageService) GetByUserID(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error) {
	return s.packageRepo.FindByUserID(ctx, userID)
}

func (s *PackageService) Delete(ctx context.Context, userID, packageID uuid.UUID, ipAddress, userAgent string) error {
	pkg, err := s.packageRepo.FindByID(ctx, packageID)
	if err != nil {
		if errors.Is(err, repository.ErrPackageNotFound) {
			return ErrPackageNotFound
		}
		return err
	}

	if pkg.UserID != userID {
		return ErrForbidden
	}

	if err := s.packageRepo.Delete(ctx, packageID); err != nil {
		return err
	}

	_ = s.auditSvc.LogPackageDeleted(ctx, userID, packageID, ipAddress, userAgent)

	return nil
}

func (s *PackageService) GetParagraphs(ctx context.Context, documentType models.DocumentType, documentID uuid.UUID) ([]models.Paragraph, error) {
	return s.packageRepo.FindParagraphsByDocumentID(ctx, documentType, documentID)
}

func (s *PackageService) GetByUserIDWithFeedback(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error) {
	return s.packageRepo.FindByUserID(ctx, userID)
}
