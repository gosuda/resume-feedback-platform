package models

import (
	"github.com/google/uuid"
)

type FeedbackTargetType string

const (
	FeedbackTargetResume      FeedbackTargetType = "resume"
	FeedbackTargetCoverLetter FeedbackTargetType = "cover_letter"
	FeedbackTargetPortfolio   FeedbackTargetType = "portfolio"
	FeedbackTargetPackage     FeedbackTargetType = "package"
)

func (t FeedbackTargetType) IsValid() bool {
	switch t {
	case FeedbackTargetResume, FeedbackTargetCoverLetter, FeedbackTargetPortfolio, FeedbackTargetPackage:
		return true
	default:
		return false
	}
}

type OverallFeedback struct {
	BaseModel
	PackageID   uuid.UUID          `gorm:"type:uuid;not null;index" json:"packageId"`
	TargetType  FeedbackTargetType `gorm:"type:varchar(20);not null" json:"targetType"`
	TargetID    *uuid.UUID         `gorm:"type:uuid" json:"targetId,omitempty"`
	AuthorID    uuid.UUID          `gorm:"type:uuid;not null;index" json:"authorId"`
	Content     string             `gorm:"type:text;not null" json:"content"`
	Status      ContentStatus      `gorm:"type:varchar(20);not null;default:'visible';index" json:"status"`
	ReportCount int                `gorm:"default:0" json:"reportCount"`
	Package     *ApplicationPackage `gorm:"foreignKey:PackageID" json:"-"`
	Author      *User              `gorm:"foreignKey:AuthorID" json:"-"`
}

func (OverallFeedback) TableName() string {
	return "overall_feedbacks"
}

func NewOverallFeedback(packageID uuid.UUID, targetType FeedbackTargetType, targetID *uuid.UUID, authorID uuid.UUID, content string) *OverallFeedback {
	return &OverallFeedback{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		PackageID:  packageID,
		TargetType: targetType,
		TargetID:   targetID,
		AuthorID:   authorID,
		Content:    content,
		Status:     ContentStatusVisible,
	}
}

func (f *OverallFeedback) Hide() {
	f.Status = ContentStatusHidden
}

func (f *OverallFeedback) Delete() {
	f.Status = ContentStatusDeleted
}

func (f *OverallFeedback) Restore() {
	f.Status = ContentStatusVisible
}

func (f *OverallFeedback) IncrementReportCount() {
	f.ReportCount++
}
