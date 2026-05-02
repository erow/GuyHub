package models

import (
	"gorm.io/gorm"
	"time"
)

// Repository 仓库模型
type Repository struct {
	ID          uint      `gorm:"primarykey" json:"id"`
	UserID      uint      `gorm:"index:idx_user_id_name,unique" json:"user_id"`
	Name        string    `gorm:"size:100;index:idx_user_id_name,unique" json:"name"`
	Description string    `gorm:"type:text" json:"description"`
	IsPublic    *bool      `gorm:"default:true" json:"is_public"`
	StarCount   int       `gorm:"default:0" json:"star_count"`
	ForkCount   int       `gorm:"default:0" json:"fork_count"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
	DeletedAt   gorm.DeletedAt `gorm:"index" json:"-"`

	// 关联
	User User `gorm:"foreignKey:UserID" json:"user,omitempty"`
}

// RepositoryMember 仓库成员模型
type RepositoryMember struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	RepositoryID uint      `gorm:"index" json:"repository_id"`
	UserID       uint      `gorm:"index" json:"user_id"`
	Role         string    `gorm:"size:20" json:"role"` // owner/admin/developer/guest
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`

	// 关联
	User         User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Repository   Repository   `gorm:"foreignKey:RepositoryID" json:"repository,omitempty"`
}

// 角色常量
const (
	RepoRoleOwner      = "owner"
	RepoRoleAdmin      = "admin"
	RepoRoleDeveloper  = "developer"
	RepoRoleGuest      = "guest"
)

// RepositoryStar 仓库星标模型
type RepositoryStar struct {
	ID           uint      `gorm:"primarykey" json:"id"`
	RepositoryID uint      `gorm:"index:idx_repo_user,unique" json:"repository_id"`
	UserID       uint      `gorm:"index:idx_repo_user,unique" json:"user_id"`
	CreatedAt    time.Time `json:"created_at"`
}

// RepositoryFork 仓库Fork模型
type RepositoryFork struct {
	ID             uint      `gorm:"primarykey" json:"id"`
	OriginalRepoID uint      `gorm:"index" json:"original_repo_id"`
	ForkedRepoID   uint      `gorm:"index" json:"forked_repo_id"`
	UserID         uint      `gorm:"index" json:"user_id"`
	CreatedAt      time.Time `json:"created_at"`
}