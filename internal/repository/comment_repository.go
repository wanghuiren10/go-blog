package repository

import (
	"go-blog/internal/domain"

	"gorm.io/gorm"
)

// CommentRepository 评论数据访问接口
type CommentRepository interface {
	Create(comment *domain.Comment) error
	FindByID(id uint) (*domain.Comment, error)
	FindByArticleID(articleID uint, page, pageSize int) ([]*domain.Comment, int64, error)
	FindByUserID(userID uint, page, pageSize int) ([]*domain.Comment, int64, error)
	FindReplies(parentID uint) ([]*domain.Comment, error)
	Update(comment *domain.Comment) error
	Delete(id uint) error
	CountByArticleID(articleID uint) (int64, error)
}

// commentRepository 评论数据访问实现
type commentRepository struct {
	db *gorm.DB
}

// NewCommentRepository 创建评论仓库
func NewCommentRepository(db *gorm.DB) CommentRepository {
	return &commentRepository{db: db}
}

// Create 创建评论
func (r *commentRepository) Create(comment *domain.Comment) error {
	return r.db.Create(comment).Error
}

// FindByID 根据ID查找评论
func (r *commentRepository) FindByID(id uint) (*domain.Comment, error) {
	var comment domain.Comment
	err := r.db.Preload("User").Preload("Article").First(&comment, id).Error
	if err != nil {
		return nil, err
	}
	return &comment, nil
}

// FindByArticleID 根据文章ID查找评论（支持分页）
func (r *commentRepository) FindByArticleID(articleID uint, page, pageSize int) ([]*domain.Comment, int64, error) {
	var comments []*domain.Comment
	var total int64

	// 只查询顶级评论（ParentID为null）
	query := r.db.Model(&domain.Comment{}).
		Where("article_id = ? AND parent_id IS NULL", articleID).
		Preload("User").
		Preload("Replies", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at ASC").Preload("User")
		})

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&comments).Error

	return comments, total, err
}

// FindByUserID 根据用户ID查找评论
func (r *commentRepository) FindByUserID(userID uint, page, pageSize int) ([]*domain.Comment, int64, error) {
	var comments []*domain.Comment
	var total int64

	query := r.db.Model(&domain.Comment{}).
		Where("user_id = ?", userID).
		Preload("Article").
		Preload("User")

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&comments).Error

	return comments, total, err
}

// FindReplies 查找回复列表
func (r *commentRepository) FindReplies(parentID uint) ([]*domain.Comment, error) {
	var replies []*domain.Comment
	err := r.db.Where("parent_id = ?", parentID).
		Preload("User").
		Order("created_at ASC").
		Find(&replies).Error
	return replies, err
}

// Update 更新评论
func (r *commentRepository) Update(comment *domain.Comment) error {
	return r.db.Save(comment).Error
}

// Delete 删除评论
func (r *commentRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Comment{}, id).Error
}

// CountByArticleID 统计文章评论数
func (r *commentRepository) CountByArticleID(articleID uint) (int64, error) {
	var count int64
	err := r.db.Model(&domain.Comment{}).Where("article_id = ?", articleID).Count(&count).Error
	return count, err
}
