package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type DocumentType string

const (
	DocumentTypeResume      DocumentType = "resume"
	DocumentTypeCoverLetter DocumentType = "cover_letter"
)

func (t DocumentType) IsValid() bool {
	switch t {
	case DocumentTypeResume, DocumentTypeCoverLetter:
		return true
	default:
		return false
	}
}

type Paragraph struct {
	ID           uuid.UUID    `gorm:"type:uuid;primary_key" json:"id"`
	DocumentType DocumentType `gorm:"type:varchar(20);not null;index:idx_paragraph_doc" json:"documentType"`
	DocumentID   uuid.UUID    `gorm:"type:uuid;not null;index:idx_paragraph_doc" json:"documentId"`
	OrderIndex   int          `gorm:"not null" json:"orderIndex"`
	Content      string       `gorm:"type:text;not null" json:"content"`
	CreatedAt    time.Time    `gorm:"not null" json:"createdAt"`
	Comments     []Comment    `gorm:"foreignKey:ParagraphID" json:"comments,omitempty"`
}

func (Paragraph) TableName() string {
	return "paragraphs"
}

func (p *Paragraph) BeforeCreate(tx *gorm.DB) error {
	if p.ID == uuid.Nil {
		p.ID = uuid.New()
	}
	return nil
}

func NewParagraph(documentType DocumentType, documentID uuid.UUID, orderIndex int, content string) *Paragraph {
	return &Paragraph{
		ID:           uuid.New(),
		DocumentType: documentType,
		DocumentID:   documentID,
		OrderIndex:   orderIndex,
		Content:      content,
		CreatedAt:    time.Now(),
	}
}
