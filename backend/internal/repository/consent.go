package repository

import (
	"context"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

type ConsentRepository struct {
	db *gorm.DB
}

func NewConsentRepository(db *gorm.DB) *ConsentRepository {
	return &ConsentRepository{db: db}
}

func (r *ConsentRepository) Create(ctx context.Context, consent *models.ConsentRecord) error {
	return r.db.WithContext(ctx).Create(consent).Error
}

func (r *ConsentRepository) CreateBatch(ctx context.Context, consents []models.ConsentRecord) error {
	if len(consents) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).Create(&consents).Error
}

func (r *ConsentRepository) FindByPackageID(ctx context.Context, packageID uuid.UUID) ([]models.ConsentRecord, error) {
	var consents []models.ConsentRecord
	err := r.db.WithContext(ctx).
		Where("package_id = ?", packageID).
		Find(&consents).Error
	return consents, err
}

func (r *ConsentRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]models.ConsentRecord, error) {
	var consents []models.ConsentRecord
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("consented_at DESC").
		Find(&consents).Error
	return consents, err
}

func (r *ConsentRepository) HasConsentsForPackage(ctx context.Context, packageID uuid.UUID, consentTypes []models.ConsentType) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ConsentRecord{}).
		Where("package_id = ? AND consent_type IN ?", packageID, consentTypes).
		Count(&count).Error
	if err != nil {
		return false, err
	}
	return count == int64(len(consentTypes)), nil
}
