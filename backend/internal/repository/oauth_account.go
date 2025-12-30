package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

var ErrOAuthAccountNotFound = errors.New("oauth account not found")

type OAuthAccountRepository struct {
	db *gorm.DB
}

func NewOAuthAccountRepository(db *gorm.DB) *OAuthAccountRepository {
	return &OAuthAccountRepository{db: db}
}

func (r *OAuthAccountRepository) Create(ctx context.Context, account *models.OAuthAccount) error {
	return r.db.WithContext(ctx).Create(account).Error
}

func (r *OAuthAccountRepository) FindByProviderAndProviderUserID(ctx context.Context, provider models.OAuthProvider, providerUserID string) (*models.OAuthAccount, error) {
	var account models.OAuthAccount
	err := r.db.WithContext(ctx).
		First(&account, "provider = ? AND provider_user_id = ?", provider, providerUserID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOAuthAccountNotFound
		}
		return nil, err
	}
	return &account, nil
}

func (r *OAuthAccountRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]models.OAuthAccount, error) {
	var accounts []models.OAuthAccount
	err := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Find(&accounts).Error
	return accounts, err
}

func (r *OAuthAccountRepository) FindByUserIDAndProvider(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider) (*models.OAuthAccount, error) {
	var account models.OAuthAccount
	err := r.db.WithContext(ctx).
		First(&account, "user_id = ? AND provider = ?", userID, provider).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrOAuthAccountNotFound
		}
		return nil, err
	}
	return &account, nil
}

func (r *OAuthAccountRepository) CountByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.OAuthAccount{}).
		Where("user_id = ?", userID).
		Count(&count).Error
	return count, err
}

func (r *OAuthAccountRepository) Update(ctx context.Context, account *models.OAuthAccount) error {
	return r.db.WithContext(ctx).Save(account).Error
}

func (r *OAuthAccountRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Delete(&models.OAuthAccount{}, "id = ?", id).Error
}

func (r *OAuthAccountRepository) DeleteByUserIDAndProvider(ctx context.Context, userID uuid.UUID, provider models.OAuthProvider) error {
	return r.db.WithContext(ctx).
		Delete(&models.OAuthAccount{}, "user_id = ? AND provider = ?", userID, provider).Error
}

func (r *OAuthAccountRepository) DeleteByUserID(ctx context.Context, userID uuid.UUID) error {
	return r.db.WithContext(ctx).
		Delete(&models.OAuthAccount{}, "user_id = ?", userID).Error
}
