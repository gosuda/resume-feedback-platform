package models

import (
	"github.com/google/uuid"
)

type CoverLetter struct {
	BaseModel
	PackageID  uuid.UUID    `gorm:"type:uuid;uniqueIndex;not null" json:"packageId"`
	Content    string       `gorm:"type:text;not null" json:"content"`
	Paragraphs []Paragraph  `gorm:"-" json:"paragraphs,omitempty"`
}

func (CoverLetter) TableName() string {
	return "cover_letters"
}

func NewCoverLetter(packageID uuid.UUID, content string) *CoverLetter {
	return &CoverLetter{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		PackageID: packageID,
		Content:   content,
	}
}
