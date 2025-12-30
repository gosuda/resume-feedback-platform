package models

import (
	"github.com/google/uuid"
)

type ContentStatus string

const (
	ContentStatusVisible ContentStatus = "visible"
	ContentStatusHidden  ContentStatus = "hidden"
	ContentStatusDeleted ContentStatus = "deleted"
)

func (s ContentStatus) IsValid() bool {
	switch s {
	case ContentStatusVisible, ContentStatusHidden, ContentStatusDeleted:
		return true
	default:
		return false
	}
}

type Comment struct {
	BaseModel
	ParagraphID uuid.UUID     `gorm:"type:uuid;not null;index" json:"paragraphId"`
	AuthorID    uuid.UUID     `gorm:"type:uuid;not null;index" json:"authorId"`
	Content     string        `gorm:"type:text;not null" json:"content"`
	Status      ContentStatus `gorm:"type:varchar(20);not null;default:'visible';index" json:"status"`
	ReportCount int           `gorm:"default:0" json:"reportCount"`
	Paragraph   *Paragraph    `gorm:"foreignKey:ParagraphID" json:"-"`
	Author      *User         `gorm:"foreignKey:AuthorID" json:"-"`
}

func (Comment) TableName() string {
	return "comments"
}

func NewComment(paragraphID, authorID uuid.UUID, content string) *Comment {
	return &Comment{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		ParagraphID: paragraphID,
		AuthorID:    authorID,
		Content:     content,
		Status:      ContentStatusVisible,
	}
}

func (c *Comment) Hide() {
	c.Status = ContentStatusHidden
}

func (c *Comment) Delete() {
	c.Status = ContentStatusDeleted
}

func (c *Comment) Restore() {
	c.Status = ContentStatusVisible
}

func (c *Comment) IncrementReportCount() {
	c.ReportCount++
}
