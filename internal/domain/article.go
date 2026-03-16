package domain

import (
	"time"

	"gorm.io/gorm"
)

// Article 文章领域模型
type Article struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Title     string         `gorm:"size:200;not null" json:"title"`
	Content   string         `gorm:"type:text;not null" json:"content"`
	Summary   string         `gorm:"size:500" json:"summary"`
	Cover     string         `gorm:"size:255" json:"cover"`
	AuthorID  uint           `gorm:"not null;index" json:"author_id"`
	Author    *User          `gorm:"foreignKey:AuthorID" json:"author,omitempty"`
	ViewCount int            `gorm:"default:0" json:"view_count"`
	Status    string         `gorm:"size:20;default:'draft'" json:"status"` // draft, published
}

// ArticleStatus 文章状态常量
const (
	ArticleStatusDraft     = "draft"
	ArticleStatusPublished = "published"
)
