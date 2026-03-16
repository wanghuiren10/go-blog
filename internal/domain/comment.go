package domain

import (
	"time"

	"gorm.io/gorm"
)

// Comment 评论领域模型
type Comment struct {
	ID        uint           `gorm:"primarykey" json:"id"`
	CreatedAt time.Time      `json:"created_at"`
	UpdatedAt time.Time      `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
	Content   string         `gorm:"type:text;not null" json:"content"` // 评论内容
	ArticleID uint           `gorm:"not null;index" json:"article_id"`  // 所属文章ID
	Article   *Article       `gorm:"foreignKey:ArticleID" json:"article,omitempty"`
	UserID    uint           `gorm:"not null;index" json:"user_id"` // 评论用户ID
	User      *User          `gorm:"foreignKey:UserID" json:"user,omitempty"`
	ParentID  *uint          `gorm:"index" json:"parent_id,omitempty"` // 父评论ID（支持回复）
	Parent    *Comment       `gorm:"foreignKey:ParentID" json:"-"`
	Replies   []Comment      `gorm:"foreignKey:ParentID" json:"replies,omitempty"` // 回复列表
}

// CanDelete 检查用户是否有权限删除评论
// 只有评论作者或文章作者可以删除评论
func (c *Comment) CanDelete(userID uint, articleAuthorID uint) bool {
	return c.UserID == userID || articleAuthorID == userID
}
