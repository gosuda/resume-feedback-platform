package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type ConsentType string

const (
	ConsentTypeTermsOfService      ConsentType = "terms_of_service"
	ConsentTypePrivacyPolicy       ConsentType = "privacy_policy"
	ConsentTypeThirdPartyDisclosure ConsentType = "third_party_disclosure"
)

func (t ConsentType) IsValid() bool {
	switch t {
	case ConsentTypeTermsOfService, ConsentTypePrivacyPolicy, ConsentTypeThirdPartyDisclosure:
		return true
	default:
		return false
	}
}

type ConsentRecord struct {
	ID             uuid.UUID   `gorm:"type:uuid;primary_key" json:"id"`
	UserID         uuid.UUID   `gorm:"type:uuid;not null;index" json:"userId"`
	PackageID      uuid.UUID   `gorm:"type:uuid;not null;index" json:"packageId"`
	ConsentType    ConsentType `gorm:"type:varchar(50);not null;index" json:"consentType"`
	ConsentVersion string      `gorm:"type:varchar(20);not null" json:"consentVersion"`
	ConsentedAt    time.Time   `gorm:"not null" json:"consentedAt"`
	IPAddress      string      `gorm:"type:varchar(45)" json:"ipAddress,omitempty"`
}

func (ConsentRecord) TableName() string {
	return "consent_records"
}

func (c *ConsentRecord) BeforeCreate(tx *gorm.DB) error {
	if c.ID == uuid.Nil {
		c.ID = uuid.New()
	}
	return nil
}

func NewConsentRecord(userID, packageID uuid.UUID, consentType ConsentType, version, ipAddress string) *ConsentRecord {
	return &ConsentRecord{
		ID:             uuid.New(),
		UserID:         userID,
		PackageID:      packageID,
		ConsentType:    consentType,
		ConsentVersion: version,
		ConsentedAt:    time.Now(),
		IPAddress:      ipAddress,
	}
}
