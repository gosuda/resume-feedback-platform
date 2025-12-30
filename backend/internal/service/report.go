package service

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

var (
	ErrReportNotFound     = errors.New("report not found")
	ErrInvalidReportTarget = errors.New("invalid report target type")
	ErrInvalidReportReason = errors.New("invalid report reason")
	ErrAlreadyReported    = errors.New("you have already reported this content")
	ErrSelfReport         = errors.New("cannot report your own content")
)

type ReportService struct {
	reportRepo   *repository.ReportRepository
	commentRepo  *repository.CommentRepository
	feedbackRepo *repository.FeedbackRepository
	auditSvc     *AuditService
}

func NewReportService(
	reportRepo *repository.ReportRepository,
	commentRepo *repository.CommentRepository,
	feedbackRepo *repository.FeedbackRepository,
	auditSvc *AuditService,
) *ReportService {
	return &ReportService{
		reportRepo:   reportRepo,
		commentRepo:  commentRepo,
		feedbackRepo: feedbackRepo,
		auditSvc:     auditSvc,
	}
}

func (s *ReportService) Create(ctx context.Context, reporterID uuid.UUID, targetType models.ReportTargetType, targetID uuid.UUID, reason models.ReportReason, description, ipAddress, userAgent string) (*models.Report, error) {
	if !targetType.IsValid() {
		return nil, ErrInvalidReportTarget
	}

	if !reason.IsValid() {
		return nil, ErrInvalidReportReason
	}

	// Check if user already reported this content
	alreadyReported, err := s.reportRepo.ExistsByReporterAndTarget(ctx, reporterID, targetType, targetID)
	if err != nil {
		return nil, err
	}
	if alreadyReported {
		return nil, ErrAlreadyReported
	}

	// Verify target exists and prevent self-reporting
	switch targetType {
	case models.ReportTargetComment:
		comment, err := s.commentRepo.FindByID(ctx, targetID)
		if err != nil {
			if errors.Is(err, repository.ErrCommentNotFound) {
				return nil, ErrCommentNotFound
			}
			return nil, err
		}
		if comment.AuthorID == reporterID {
			return nil, ErrSelfReport
		}
	case models.ReportTargetFeedback:
		feedback, err := s.feedbackRepo.FindByID(ctx, targetID)
		if err != nil {
			if errors.Is(err, repository.ErrFeedbackNotFound) {
				return nil, ErrFeedbackNotFound
			}
			return nil, err
		}
		if feedback.AuthorID == reporterID {
			return nil, ErrSelfReport
		}
	}

	report := models.NewReport(reporterID, targetType, targetID, reason, description)
	if err := s.reportRepo.Create(ctx, report); err != nil {
		return nil, err
	}

	// Increment report count on target content
	switch targetType {
	case models.ReportTargetComment:
		_ = s.commentRepo.IncrementReportCount(ctx, targetID)
	case models.ReportTargetFeedback:
		_ = s.feedbackRepo.IncrementReportCount(ctx, targetID)
	}

	_ = s.auditSvc.LogReportCreated(ctx, reporterID, report.ID, string(targetType), ipAddress, userAgent)

	// Auto-hide if threshold reached
	if err := s.checkAndHideContent(ctx, targetType, targetID); err != nil {
		return nil, err
	}

	return report, nil
}

func (s *ReportService) checkAndHideContent(ctx context.Context, targetType models.ReportTargetType, targetID uuid.UUID) error {
	count, err := s.reportRepo.CountByTargetID(ctx, targetType, targetID)
	if err != nil {
		return err
	}

	if count >= ReportThreshold {
		switch targetType {
		case models.ReportTargetComment:
			if _, err := s.commentRepo.HideIfReportThreshold(ctx, targetID, ReportThreshold); err != nil {
				return err
			}
			_ = s.auditSvc.LogContentHidden(ctx, "comment", targetID, "report_threshold")
		case models.ReportTargetFeedback:
			if _, err := s.feedbackRepo.HideIfReportThreshold(ctx, targetID, ReportThreshold); err != nil {
				return err
			}
			_ = s.auditSvc.LogContentHidden(ctx, "feedback", targetID, "report_threshold")
		}
	}

	return nil
}

func (s *ReportService) GetByReporterID(ctx context.Context, reporterID uuid.UUID) ([]models.Report, error) {
	return s.reportRepo.FindByReporterID(ctx, reporterID)
}
