package models

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type AuditAction string

const (
	AuditActionLogin           AuditAction = "login"
	AuditActionLogout          AuditAction = "logout"
	AuditActionLoginFailed     AuditAction = "login_failed"
	AuditActionAccountCreated  AuditAction = "account_created"
	AuditActionAccountLinked   AuditAction = "account_linked"
	AuditActionAccountUnlinked AuditAction = "account_unlinked"
	AuditActionAccountDeleted  AuditAction = "account_deleted"
	AuditActionPackageCreated  AuditAction = "package_created"
	AuditActionPackageDeleted  AuditAction = "package_deleted"
	AuditActionCommentCreated  AuditAction = "comment_created"
	AuditActionFeedbackCreated AuditAction = "feedback_created"
	AuditActionReportCreated   AuditAction = "report_created"
	AuditActionContentHidden   AuditAction = "content_hidden"
)

type AuditLog struct {
	ID           uuid.UUID        `gorm:"type:uuid;primary_key" json:"id"`
	UserID       *uuid.UUID       `gorm:"type:uuid;index" json:"userId,omitempty"`
	Action       AuditAction      `gorm:"type:varchar(50);not null;index" json:"action"`
	ResourceType string           `gorm:"type:varchar(50)" json:"resourceType,omitempty"`
	ResourceID   *uuid.UUID       `gorm:"type:uuid" json:"resourceId,omitempty"`
	IPAddress    string           `gorm:"type:varchar(45)" json:"ipAddress,omitempty"`
	UserAgent    string           `gorm:"type:text" json:"userAgent,omitempty"`
	Metadata     *json.RawMessage `gorm:"type:jsonb" json:"metadata,omitempty"`
	CreatedAt    time.Time        `gorm:"not null;index" json:"createdAt"`
}

func (AuditLog) TableName() string {
	return "audit_logs"
}

func (a *AuditLog) BeforeCreate(tx *gorm.DB) error {
	if a.ID == uuid.Nil {
		a.ID = uuid.New()
	}
	return nil
}

func NewAuditLog(userID *uuid.UUID, action AuditAction, ipAddress, userAgent string) *AuditLog {
	return &AuditLog{
		ID:        uuid.New(),
		UserID:    userID,
		Action:    action,
		IPAddress: ipAddress,
		UserAgent: userAgent,
		CreatedAt: time.Now(),
	}
}

func (a *AuditLog) WithResource(resourceType string, resourceID uuid.UUID) *AuditLog {
	a.ResourceType = resourceType
	a.ResourceID = &resourceID
	return a
}

func (a *AuditLog) WithMetadata(metadata map[string]interface{}) *AuditLog {
	if data, err := json.Marshal(metadata); err == nil {
		raw := json.RawMessage(data)
		a.Metadata = &raw
	}
	return a
}
