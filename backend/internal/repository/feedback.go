package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

var ErrFeedbackNotFound = errors.New("feedback not found")

type FeedbackRepository struct {
	db *gorm.DB
}

func NewFeedbackRepository(db *gorm.DB) *FeedbackRepository {
	return &FeedbackRepository{db: db}
}

func (r *FeedbackRepository) Create(ctx context.Context, feedback *models.OverallFeedback) error {
	return r.db.WithContext(ctx).Create(feedback).Error
}

func (r *FeedbackRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.OverallFeedback, error) {
	var feedback models.OverallFeedback
	err := r.db.WithContext(ctx).First(&feedback, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrFeedbackNotFound
		}
		return nil, err
	}
	return &feedback, nil
}

func (r *FeedbackRepository) FindByPackageID(ctx context.Context, packageID uuid.UUID) ([]models.OverallFeedback, error) {
	var feedbacks []models.OverallFeedback
	err := r.db.WithContext(ctx).
		Where("package_id = ? AND status = ?", packageID, models.ContentStatusVisible).
		Order("created_at ASC").
		Find(&feedbacks).Error
	return feedbacks, err
}

func (r *FeedbackRepository) FindByPackageIDAndTargetType(ctx context.Context, packageID uuid.UUID, targetType models.FeedbackTargetType) ([]models.OverallFeedback, error) {
	var feedbacks []models.OverallFeedback
	err := r.db.WithContext(ctx).
		Where("package_id = ? AND target_type = ? AND status = ?", packageID, targetType, models.ContentStatusVisible).
		Order("created_at ASC").
		Find(&feedbacks).Error
	return feedbacks, err
}

func (r *FeedbackRepository) FindByAuthorID(ctx context.Context, authorID uuid.UUID) ([]models.OverallFeedback, error) {
	var feedbacks []models.OverallFeedback
	err := r.db.WithContext(ctx).
		Where("author_id = ? AND status != ?", authorID, models.ContentStatusDeleted).
		Order("created_at DESC").
		Find(&feedbacks).Error
	return feedbacks, err
}

func (r *FeedbackRepository) CountByPackageID(ctx context.Context, packageID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.OverallFeedback{}).
		Where("package_id = ? AND status = ?", packageID, models.ContentStatusVisible).
		Count(&count).Error
	return count, err
}

func (r *FeedbackRepository) Update(ctx context.Context, feedback *models.OverallFeedback) error {
	return r.db.WithContext(ctx).Save(feedback).Error
}

func (r *FeedbackRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.OverallFeedback{}).
		Where("id = ?", id).
		Update("status", models.ContentStatusDeleted).Error
}

func (r *FeedbackRepository) IncrementReportCount(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.OverallFeedback{}).
		Where("id = ?", id).
		UpdateColumn("report_count", gorm.Expr("report_count + 1")).Error
}

func (r *FeedbackRepository) HideIfReportThreshold(ctx context.Context, id uuid.UUID, threshold int) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&models.OverallFeedback{}).
		Where("id = ? AND report_count >= ? AND status = ?", id, threshold, models.ContentStatusVisible).
		Update("status", models.ContentStatusHidden)
	return result.RowsAffected > 0, result.Error
}
