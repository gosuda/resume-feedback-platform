package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

var ErrPackageNotFound = errors.New("package not found")

type PackageRepository struct {
	db *gorm.DB
}

func NewPackageRepository(db *gorm.DB) *PackageRepository {
	return &PackageRepository{db: db}
}

func (r *PackageRepository) Create(ctx context.Context, pkg *models.ApplicationPackage) error {
	return r.db.WithContext(ctx).Create(pkg).Error
}

func (r *PackageRepository) CreateWithDocuments(ctx context.Context, pkg *models.ApplicationPackage, resume *models.Resume, coverLetter *models.CoverLetter, portfolio *models.Portfolio, paragraphs []models.Paragraph) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(pkg).Error; err != nil {
			return err
		}

		if resume != nil {
			if err := tx.Create(resume).Error; err != nil {
				return err
			}
		}

		if coverLetter != nil {
			if err := tx.Create(coverLetter).Error; err != nil {
				return err
			}
		}

		if portfolio != nil {
			if err := tx.Create(portfolio).Error; err != nil {
				return err
			}
		}

		if len(paragraphs) > 0 {
			if err := tx.Create(&paragraphs).Error; err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *PackageRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.ApplicationPackage, error) {
	var pkg models.ApplicationPackage
	err := r.db.WithContext(ctx).First(&pkg, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	return &pkg, nil
}

func (r *PackageRepository) FindByIDWithDocuments(ctx context.Context, id uuid.UUID) (*models.ApplicationPackage, error) {
	var pkg models.ApplicationPackage
	err := r.db.WithContext(ctx).
		Preload("Resume").
		Preload("CoverLetter").
		Preload("Portfolio").
		First(&pkg, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrPackageNotFound
		}
		return nil, err
	}
	return &pkg, nil
}

func (r *PackageRepository) FindByUserID(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error) {
	var packages []models.ApplicationPackage
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status != ?", userID, models.PackageStatusDeleted).
		Order("created_at DESC").
		Find(&packages).Error
	return packages, err
}

func (r *PackageRepository) FindActiveByUserID(ctx context.Context, userID uuid.UUID) ([]models.ApplicationPackage, error) {
	var packages []models.ApplicationPackage
	err := r.db.WithContext(ctx).
		Where("user_id = ? AND status = ?", userID, models.PackageStatusActive).
		Order("created_at DESC").
		Find(&packages).Error
	return packages, err
}

func (r *PackageRepository) CountActiveByUserID(ctx context.Context, userID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.ApplicationPackage{}).
		Where("user_id = ? AND status = ?", userID, models.PackageStatusActive).
		Count(&count).Error
	return count, err
}

func (r *PackageRepository) FindForFeed(ctx context.Context, excludeUserID uuid.UUID, limit int, cursor string) ([]models.ApplicationPackage, error) {
	var packages []models.ApplicationPackage
	query := r.db.WithContext(ctx).
		Where("user_id != ? AND status = ?", excludeUserID, models.PackageStatusActive).
		Preload("Resume").
		Preload("CoverLetter").
		Preload("Portfolio").
		Order("created_at DESC").
		Limit(limit)

	if cursor != "" {
		cursorID, err := uuid.Parse(cursor)
		if err == nil {
			var cursorPkg models.ApplicationPackage
			if r.db.First(&cursorPkg, "id = ?", cursorID).Error == nil {
				query = query.Where("created_at < ?", cursorPkg.CreatedAt)
			}
		}
	}

	err := query.Find(&packages).Error
	return packages, err
}

func (r *PackageRepository) Update(ctx context.Context, pkg *models.ApplicationPackage) error {
	return r.db.WithContext(ctx).Save(pkg).Error
}

func (r *PackageRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		tx.Delete(&models.Paragraph{}, "document_id IN (SELECT id FROM resumes WHERE package_id = ?)", id)
		tx.Delete(&models.Paragraph{}, "document_id IN (SELECT id FROM cover_letters WHERE package_id = ?)", id)
		tx.Delete(&models.Resume{}, "package_id = ?", id)
		tx.Delete(&models.CoverLetter{}, "package_id = ?", id)
		tx.Delete(&models.Portfolio{}, "package_id = ?", id)
		tx.Delete(&models.ConsentRecord{}, "package_id = ?", id)

		return tx.Model(&models.ApplicationPackage{}).
			Where("id = ?", id).
			Update("status", models.PackageStatusDeleted).Error
	})
}

func (r *PackageRepository) FindParagraphsByDocumentID(ctx context.Context, documentType models.DocumentType, documentID uuid.UUID) ([]models.Paragraph, error) {
	var paragraphs []models.Paragraph
	err := r.db.WithContext(ctx).
		Where("document_type = ? AND document_id = ?", documentType, documentID).
		Order("order_index ASC").
		Find(&paragraphs).Error
	return paragraphs, err
}
