package models

import (
	"time"

	"github.com/google/uuid"
)

type User struct {
	BaseModel
	Email         string     `gorm:"type:varchar(255);uniqueIndex;not null" json:"email"`
	LastLoginAt   *time.Time `json:"lastLoginAt,omitempty"`
	IsAdmin       bool       `gorm:"default:false" json:"isAdmin"`
	IsAnonymous   bool       `gorm:"default:false" json:"isAnonymous"`
	OAuthAccounts []OAuthAccount `gorm:"foreignKey:UserID" json:"oauthAccounts,omitempty"`
}

func (User) TableName() string {
	return "users"
}

func NewUser(email string) *User {
	return &User{
		BaseModel: BaseModel{
			ID: uuid.New(),
		},
		Email: email,
	}
}

func NewAnonymousUser() *User {
	id := uuid.New()
	return &User{
		BaseModel: BaseModel{
			ID: id,
		},
		Email:       "guest_" + id.String()[:8] + "@anonymous.local",
		IsAnonymous: true,
	}
}
