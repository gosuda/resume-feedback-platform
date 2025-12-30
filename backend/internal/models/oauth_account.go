package models

import (
	"github.com/google/uuid"
)

type OAuthProvider string

const (
	ProviderGoogle OAuthProvider = "google"
	ProviderKakao  OAuthProvider = "kakao"
	ProviderNaver  OAuthProvider = "naver"
)

func (p OAuthProvider) IsValid() bool {
	switch p {
	case ProviderGoogle, ProviderKakao, ProviderNaver:
		return true
	default:
		return false
	}
}

type OAuthAccount struct {
	BaseModel
	UserID            uuid.UUID     `gorm:"type:uuid;not null;index" json:"userId"`
	Provider          OAuthProvider `gorm:"type:varchar(50);not null" json:"provider"`
	ProviderUserID    string        `gorm:"type:varchar(255);not null" json:"providerUserId"`
	Email             string        `gorm:"type:varchar(255)" json:"email,omitempty"`
	Name              string        `gorm:"type:varchar(255)" json:"name,omitempty"`
	ProfilePictureURL string        `gorm:"type:text" json:"profilePictureUrl,omitempty"`
	User              *User         `gorm:"foreignKey:UserID" json:"-"`
}

func (OAuthAccount) TableName() string {
	return "oauth_accounts"
}

func NewOAuthAccount(userID uuid.UUID, provider OAuthProvider, providerUserID, email, name string) *OAuthAccount {
	return &OAuthAccount{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		UserID:         userID,
		Provider:       provider,
		ProviderUserID: providerUserID,
		Email:          email,
		Name:           name,
	}
}
