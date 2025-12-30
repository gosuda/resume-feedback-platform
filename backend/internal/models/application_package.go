package models

import (
	"time"

	"github.com/google/uuid"
)

type PackageStatus string

const (
	PackageStatusActive  PackageStatus = "active"
	PackageStatusHidden  PackageStatus = "hidden"
	PackageStatusDeleted PackageStatus = "deleted"
)

func (s PackageStatus) IsValid() bool {
	switch s {
	case PackageStatusActive, PackageStatusHidden, PackageStatusDeleted:
		return true
	default:
		return false
	}
}

type ApplicationPackage struct {
	BaseModel
	UserID      uuid.UUID     `gorm:"type:uuid;not null;index" json:"userId"`
	Title       string        `gorm:"type:varchar(200)" json:"title,omitempty"`
	Status      PackageStatus `gorm:"type:varchar(20);not null;default:'active';index" json:"status"`
	ExpiresAt   time.Time     `gorm:"not null;index" json:"expiresAt"`
	User        *User         `gorm:"foreignKey:UserID" json:"-"`
	Resume      *Resume       `gorm:"foreignKey:PackageID" json:"resume,omitempty"`
	CoverLetter *CoverLetter  `gorm:"foreignKey:PackageID" json:"coverLetter,omitempty"`
	Portfolio   *Portfolio    `gorm:"foreignKey:PackageID" json:"portfolio,omitempty"`
}

func (ApplicationPackage) TableName() string {
	return "application_packages"
}

func NewApplicationPackage(userID uuid.UUID, title string) *ApplicationPackage {
	now := time.Now()
	return &ApplicationPackage{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		UserID:    userID,
		Title:     title,
		Status:    PackageStatusActive,
		ExpiresAt: now.AddDate(0, 0, 30), // 30 days from now
	}
}

func (p *ApplicationPackage) IsExpired() bool {
	return time.Now().After(p.ExpiresAt)
}

func (p *ApplicationPackage) IsActive() bool {
	return p.Status == PackageStatusActive && !p.IsExpired()
}

func (p *ApplicationPackage) Hide() {
	p.Status = PackageStatusHidden
}

func (p *ApplicationPackage) Delete() {
	p.Status = PackageStatusDeleted
}

func (p *ApplicationPackage) Restore() {
	p.Status = PackageStatusActive
}
