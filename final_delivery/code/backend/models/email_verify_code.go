package models

import (
	"time"
	"gorm.io/gorm"
)

// EmailVerifyCode 邮箱验证码模型
type EmailVerifyCode struct {
	ID         uint           `gorm:"primaryKey" json:"id"`
	UserID     uint           `gorm:"not null;index" json:"user_id"` // 用户ID
	Email      string         `gorm:"size:100;not null;index" json:"email"`
	Code       string         `gorm:"size:6;not null" json:"code"`
	ExpiresAt  time.Time      `gorm:"not null" json:"expires_at"`
	Used       bool           `gorm:"default:false" json:"used"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	DeletedAt  gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 指定表名
func (EmailVerifyCode) TableName() string {
	return "email_verify_codes"
}
