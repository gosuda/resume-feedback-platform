package service

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

const MinFeedbackLength = 50

var (
	ErrFeedbackNotFound  = errors.New("feedback not found")
	ErrFeedbackTooShort  = errors.New("feedback must be at least 50 characters")
	ErrSelfFeedback      = errors.New("cannot give feedback on your own document")
	ErrInvalidTargetType = errors.New("invalid target type")
)

type FeedbackService struct {
	feedbackRepo *repository.FeedbackRepository
	packageRepo  *repository.PackageRepository
	auditSvc     *AuditService
}

func NewFeedbackService(
	feedbackRepo *repository.FeedbackRepository,
	packageRepo *repository.PackageRepository,
	auditSvc *AuditService,
) *FeedbackService {
	return &FeedbackService{
		feedbackRepo: feedbackRepo,
		packageRepo:  packageRepo,
		auditSvc:     auditSvc,
	}
}

func (s *FeedbackService) Create(ctx context.Context, packageID uuid.UUID, targetType models.FeedbackTargetType, targetID *uuid.UUID, authorID uuid.UUID, content, ipAddress, userAgent string) (*models.OverallFeedback, error) {
	if utf8.RuneCountInString(content) < MinFeedbackLength {
		return nil, ErrFeedbackTooShort
	}

	if !targetType.IsValid() {
		return nil, ErrInvalidTargetType
	}

	pkg, err := s.packageRepo.FindByID(ctx, packageID)
	if err != nil {
		if errors.Is(err, repository.ErrPackageNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}

	if pkg.UserID == authorID {
		return nil, ErrSelfFeedback
	}

	feedback := models.NewOverallFeedback(packageID, targetType, targetID, authorID, content)
	if err := s.feedbackRepo.Create(ctx, feedback); err != nil {
		return nil, err
	}

	_ = s.auditSvc.LogFeedbackCreated(ctx, authorID, feedback.ID, ipAddress, userAgent)

	return feedback, nil
}

func (s *FeedbackService) GetByPackageID(ctx context.Context, packageID uuid.UUID) ([]models.OverallFeedback, error) {
	return s.feedbackRepo.FindByPackageID(ctx, packageID)
}

func (s *FeedbackService) GetByPackageIDAndTargetType(ctx context.Context, packageID uuid.UUID, targetType models.FeedbackTargetType) ([]models.OverallFeedback, error) {
	return s.feedbackRepo.FindByPackageIDAndTargetType(ctx, packageID, targetType)
}

func (s *FeedbackService) GetByAuthorID(ctx context.Context, authorID uuid.UUID) ([]models.OverallFeedback, error) {
	return s.feedbackRepo.FindByAuthorID(ctx, authorID)
}

func (s *FeedbackService) CountByPackageID(ctx context.Context, packageID uuid.UUID) (int64, error) {
	return s.feedbackRepo.CountByPackageID(ctx, packageID)
}
