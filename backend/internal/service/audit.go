package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"github.com/resume-feedback-platform/backend/internal/repository"
)

type AuditService struct {
	repo *repository.AuditLogRepository
}

func NewAuditService(repo *repository.AuditLogRepository) *AuditService {
	return &AuditService{
		repo: repo,
	}
}

func (s *AuditService) Log(ctx context.Context, log *models.AuditLog) error {
	return s.repo.Create(ctx, log)
}

func (s *AuditService) LogLogin(ctx context.Context, userID uuid.UUID, provider string, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionLogin, ipAddress, userAgent)
	log.WithMetadata(map[string]interface{}{
		"provider": provider,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogLogout(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionLogout, ipAddress, userAgent)
	return s.Log(ctx, log)
}

func (s *AuditService) LogLoginFailed(ctx context.Context, provider, reason, ipAddress, userAgent string) error {
	log := models.NewAuditLog(nil, models.AuditActionLoginFailed, ipAddress, userAgent)
	log.WithMetadata(map[string]interface{}{
		"provider": provider,
		"reason":   reason,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogAccountCreated(ctx context.Context, userID uuid.UUID, provider, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionAccountCreated, ipAddress, userAgent)
	log.WithMetadata(map[string]interface{}{
		"provider": provider,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogAccountLinked(ctx context.Context, userID uuid.UUID, provider, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionAccountLinked, ipAddress, userAgent)
	log.WithMetadata(map[string]interface{}{
		"provider": provider,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogPackageCreated(ctx context.Context, userID, packageID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionPackageCreated, ipAddress, userAgent)
	log.WithResource("package", packageID)
	return s.Log(ctx, log)
}

func (s *AuditService) LogPackageDeleted(ctx context.Context, userID, packageID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionPackageDeleted, ipAddress, userAgent)
	log.WithResource("package", packageID)
	return s.Log(ctx, log)
}

func (s *AuditService) LogCommentCreated(ctx context.Context, userID, commentID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionCommentCreated, ipAddress, userAgent)
	log.WithResource("comment", commentID)
	return s.Log(ctx, log)
}

func (s *AuditService) LogFeedbackCreated(ctx context.Context, userID, feedbackID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionFeedbackCreated, ipAddress, userAgent)
	log.WithResource("feedback", feedbackID)
	return s.Log(ctx, log)
}

func (s *AuditService) LogReportCreated(ctx context.Context, userID, reportID uuid.UUID, targetType string, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionReportCreated, ipAddress, userAgent)
	log.WithResource("report", reportID)
	log.WithMetadata(map[string]interface{}{
		"target_type": targetType,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogContentHidden(ctx context.Context, contentType string, contentID uuid.UUID, reason string) error {
	log := models.NewAuditLog(nil, models.AuditActionContentHidden, "", "")
	log.WithResource(contentType, contentID)
	log.WithMetadata(map[string]interface{}{
		"reason": reason,
	})
	return s.Log(context.Background(), log)
}

func (s *AuditService) LogAccountUnlinked(ctx context.Context, userID uuid.UUID, provider, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionAccountUnlinked, ipAddress, userAgent)
	log.WithMetadata(map[string]interface{}{
		"provider": provider,
	})
	return s.Log(ctx, log)
}

func (s *AuditService) LogAccountDeleted(ctx context.Context, userID uuid.UUID, ipAddress, userAgent string) error {
	log := models.NewAuditLog(&userID, models.AuditActionAccountDeleted, ipAddress, userAgent)
	return s.Log(ctx, log)
}
