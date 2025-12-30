package models

import (
	"github.com/google/uuid"
)

type Portfolio struct {
	BaseModel
	PackageID   uuid.UUID `gorm:"type:uuid;uniqueIndex;not null" json:"packageId"`
	URL         string    `gorm:"type:text;not null" json:"url"`
	Description string    `gorm:"type:text" json:"description,omitempty"`
}

func (Portfolio) TableName() string {
	return "portfolios"
}

func NewPortfolio(packageID uuid.UUID, url, description string) *Portfolio {
	return &Portfolio{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		PackageID:   packageID,
		URL:         url,
		Description: description,
	}
}
