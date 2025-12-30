package models

import (
	"github.com/google/uuid"
)

type Resume struct {
	BaseModel
	PackageID  uuid.UUID    `gorm:"type:uuid;uniqueIndex;not null" json:"packageId"`
	Content    string       `gorm:"type:text;not null" json:"content"`
	Paragraphs []Paragraph  `gorm:"-" json:"paragraphs,omitempty"`
}

func (Resume) TableName() string {
	return "resumes"
}

func NewResume(packageID uuid.UUID, content string) *Resume {
	return &Resume{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		PackageID: packageID,
		Content:   content,
	}
}
