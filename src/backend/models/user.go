package models

import (
	"time"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

// User 用户模型
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"size:50;unique;not null" json:"username"`
	Email        string         `gorm:"size:100;unique;not null" json:"email"`
	PasswordHash string         `gorm:"size:255;not null" json:"-"` // 密码哈希不返回给前端
	Avatar       string         `gorm:"size:255" json:"avatar"`
	Bio          string         `gorm:"size:500" json:"bio"` // 个人简介
	IsVerified   bool           `gorm:"default:false" json:"is_verified"` // 邮箱是否验证
	Status       int            `gorm:"default:1" json:"status"` // 1:正常 2:禁用 3:已删除
	LastLoginAt  *time.Time     `json:"last_login_at,omitempty"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// SetPassword 设置密码（自动bcrypt加密）
func (u *User) SetPassword(password string) error {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	u.PasswordHash = string(hash)
	return nil
}

// CheckPassword 校验密码
func (u *User) CheckPassword(password string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(password))
	return err == nil
}

// TableName 指定表名
func (User) TableName() string {
	return "users"
}
