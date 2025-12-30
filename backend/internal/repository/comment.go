package repository

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/resume-feedback-platform/backend/internal/models"
	"gorm.io/gorm"
)

var ErrCommentNotFound = errors.New("comment not found")

type CommentRepository struct {
	db *gorm.DB
}

func NewCommentRepository(db *gorm.DB) *CommentRepository {
	return &CommentRepository{db: db}
}

func (r *CommentRepository) Create(ctx context.Context, comment *models.Comment) error {
	return r.db.WithContext(ctx).Create(comment).Error
}

func (r *CommentRepository) FindByID(ctx context.Context, id uuid.UUID) (*models.Comment, error) {
	var comment models.Comment
	err := r.db.WithContext(ctx).First(&comment, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrCommentNotFound
		}
		return nil, err
	}
	return &comment, nil
}

func (r *CommentRepository) FindByParagraphID(ctx context.Context, paragraphID uuid.UUID) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.WithContext(ctx).
		Where("paragraph_id = ? AND status = ?", paragraphID, models.ContentStatusVisible).
		Order("created_at ASC").
		Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) FindByAuthorID(ctx context.Context, authorID uuid.UUID) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.WithContext(ctx).
		Where("author_id = ? AND status != ?", authorID, models.ContentStatusDeleted).
		Order("created_at DESC").
		Find(&comments).Error
	return comments, err
}

func (r *CommentRepository) CountByParagraphID(ctx context.Context, paragraphID uuid.UUID) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("paragraph_id = ? AND status = ?", paragraphID, models.ContentStatusVisible).
		Count(&count).Error
	return count, err
}

func (r *CommentRepository) FindByPackageID(ctx context.Context, packageID uuid.UUID) ([]models.Comment, error) {
	var comments []models.Comment
	err := r.db.WithContext(ctx).
		Joins("JOIN paragraphs ON paragraphs.id = comments.paragraph_id").
		Joins("JOIN resumes ON resumes.id = paragraphs.document_id AND paragraphs.document_type = 'resume'").
		Where("resumes.package_id = ? AND comments.status = ?", packageID, models.ContentStatusVisible).
		Order("comments.created_at ASC").
		Find(&comments).Error
	if err != nil {
		return nil, err
	}

	// Also get comments from cover letters
	var coverLetterComments []models.Comment
	err = r.db.WithContext(ctx).
		Joins("JOIN paragraphs ON paragraphs.id = comments.paragraph_id").
		Joins("JOIN cover_letters ON cover_letters.id = paragraphs.document_id AND paragraphs.document_type = 'cover_letter'").
		Where("cover_letters.package_id = ? AND comments.status = ?", packageID, models.ContentStatusVisible).
		Order("comments.created_at ASC").
		Find(&coverLetterComments).Error
	if err != nil {
		return nil, err
	}

	return append(comments, coverLetterComments...), nil
}

func (r *CommentRepository) Update(ctx context.Context, comment *models.Comment) error {
	return r.db.WithContext(ctx).Save(comment).Error
}

func (r *CommentRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("id = ?", id).
		Update("status", models.ContentStatusDeleted).Error
}

func (r *CommentRepository) IncrementReportCount(ctx context.Context, id uuid.UUID) error {
	return r.db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("id = ?", id).
		UpdateColumn("report_count", gorm.Expr("report_count + 1")).Error
}

func (r *CommentRepository) HideIfReportThreshold(ctx context.Context, id uuid.UUID, threshold int) (bool, error) {
	result := r.db.WithContext(ctx).
		Model(&models.Comment{}).
		Where("id = ? AND report_count >= ? AND status = ?", id, threshold, models.ContentStatusVisible).
		Update("status", models.ContentStatusHidden)
	return result.RowsAffected > 0, result.Error
}
