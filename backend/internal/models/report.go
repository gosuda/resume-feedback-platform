package models

import (
	"time"

	"github.com/google/uuid"
)

type ReportTargetType string

const (
	ReportTargetComment  ReportTargetType = "comment"
	ReportTargetFeedback ReportTargetType = "overall_feedback"
)

func (r ReportTargetType) IsValid() bool {
	switch r {
	case ReportTargetComment, ReportTargetFeedback:
		return true
	default:
		return false
	}
}

type ReportReason string

const (
	ReportReasonSpam         ReportReason = "spam"
	ReportReasonHarassment   ReportReason = "harassment"
	ReportReasonInappropriate ReportReason = "inappropriate"
	ReportReasonPersonalInfo ReportReason = "personal_info"
	ReportReasonOther        ReportReason = "other"
)

func (r ReportReason) IsValid() bool {
	switch r {
	case ReportReasonSpam, ReportReasonHarassment, ReportReasonInappropriate, ReportReasonPersonalInfo, ReportReasonOther:
		return true
	default:
		return false
	}
}

type ReportStatus string

const (
	ReportStatusPending  ReportStatus = "pending"
	ReportStatusReviewed ReportStatus = "reviewed"
	ReportStatusDismissed ReportStatus = "dismissed"
)

type Report struct {
	BaseModel
	ReporterID   uuid.UUID        `gorm:"type:uuid;not null;index"`
	TargetType   ReportTargetType `gorm:"type:varchar(20);not null"`
	TargetID     uuid.UUID        `gorm:"type:uuid;not null;index"`
	Reason       ReportReason     `gorm:"type:varchar(20);not null"`
	Description  string           `gorm:"type:text"`
	Status       ReportStatus     `gorm:"type:varchar(20);not null;default:'pending'"`
	ReviewedAt   *time.Time
	ReviewedBy   *uuid.UUID       `gorm:"type:uuid"`
	ReviewNotes  string           `gorm:"type:text"`
}

func NewReport(reporterID uuid.UUID, targetType ReportTargetType, targetID uuid.UUID, reason ReportReason, description string) *Report {
	return &Report{
		BaseModel:   NewBaseModel(),
		ReporterID:  reporterID,
		TargetType:  targetType,
		TargetID:    targetID,
		Reason:      reason,
		Description: description,
		Status:      ReportStatusPending,
	}
}
