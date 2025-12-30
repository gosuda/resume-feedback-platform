package service

import (
	"context"
	"errors"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

const (
	MinCommentLength  = 5
	ReportThreshold   = 3
)

var (
	ErrCommentNotFound    = errors.New("comment not found")
	ErrCommentTooShort    = errors.New("comment must be at least 5 characters")
	ErrSelfComment        = errors.New("cannot comment on your own document")
	ErrParagraphNotFound  = errors.New("paragraph not found")
)

type CommentService struct {
	commentRepo *repository.CommentRepository
	packageRepo *repository.PackageRepository
	auditSvc    *AuditService
}

func NewCommentService(
	commentRepo *repository.CommentRepository,
	packageRepo *repository.PackageRepository,
	auditSvc *AuditService,
) *CommentService {
	return &CommentService{
		commentRepo: commentRepo,
		packageRepo: packageRepo,
		auditSvc:    auditSvc,
	}
}

func (s *CommentService) Create(ctx context.Context, packageID, paragraphID, authorID uuid.UUID, content, ipAddress, userAgent string) (*models.Comment, error) {
	if utf8.RuneCountInString(content) < MinCommentLength {
		return nil, ErrCommentTooShort
	}

	pkg, err := s.packageRepo.FindByID(ctx, packageID)
	if err != nil {
		if errors.Is(err, repository.ErrPackageNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}

	if pkg.UserID == authorID {
		return nil, ErrSelfComment
	}

	comment := models.NewComment(paragraphID, authorID, content)
	if err := s.commentRepo.Create(ctx, comment); err != nil {
		return nil, err
	}

	_ = s.auditSvc.LogCommentCreated(ctx, authorID, comment.ID, ipAddress, userAgent)

	return comment, nil
}

func (s *CommentService) GetByParagraphID(ctx context.Context, paragraphID uuid.UUID) ([]models.Comment, error) {
	return s.commentRepo.FindByParagraphID(ctx, paragraphID)
}

func (s *CommentService) GetByAuthorID(ctx context.Context, authorID uuid.UUID) ([]models.Comment, error) {
	return s.commentRepo.FindByAuthorID(ctx, authorID)
}

func (s *CommentService) CountByParagraphID(ctx context.Context, paragraphID uuid.UUID) (int64, error) {
	return s.commentRepo.CountByParagraphID(ctx, paragraphID)
}

func (s *CommentService) GetByPackageID(ctx context.Context, packageID uuid.UUID) ([]models.Comment, error) {
	return s.commentRepo.FindByPackageID(ctx, packageID)
}
