package repository

import (
	"go-blog/internal/domain"

	"gorm.io/gorm"
)

// ArticleRepository 文章数据访问接口
type ArticleRepository interface {
	Create(article *domain.Article) error
	FindByID(id uint) (*domain.Article, error)
	FindByIDWithAuthor(id uint) (*domain.Article, error)
	FindAll(page, pageSize int, status string, authorID uint) ([]*domain.Article, int64, error)
	FindByAuthorID(authorID uint, page, pageSize int) ([]*domain.Article, int64, error)
	Update(article *domain.Article) error
	UpdateFields(id uint, fields map[string]interface{}) error
	Delete(id uint) error
	IncrementViewCount(id uint) error
}

// articleRepository 文章数据访问实现
type articleRepository struct {
	db *gorm.DB
}

// NewArticleRepository 创建文章仓库
func NewArticleRepository(db *gorm.DB) ArticleRepository {
	return &articleRepository{db: db}
}

// Create 创建文章
func (r *articleRepository) Create(article *domain.Article) error {
	return r.db.Create(article).Error
}

// FindByID 根据ID查找文章
func (r *articleRepository) FindByID(id uint) (*domain.Article, error) {
	var article domain.Article
	err := r.db.First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// FindByIDWithAuthor 根据ID查找文章（包含作者信息）
func (r *articleRepository) FindByIDWithAuthor(id uint) (*domain.Article, error) {
	var article domain.Article
	err := r.db.Preload("Author").First(&article, id).Error
	if err != nil {
		return nil, err
	}
	return &article, nil
}

// FindAll 查找所有文章（支持分页和筛选）
func (r *articleRepository) FindAll(page, pageSize int, status string, authorID uint) ([]*domain.Article, int64, error) {
	var articles []*domain.Article
	var total int64

	query := r.db.Model(&domain.Article{}).Preload("Author")

	// 状态筛选
	if status != "" {
		query = query.Where("status = ?", status)
	}

	// 作者筛选（用于游客只看已发布）
	if authorID == 0 && status == "" {
		query = query.Where("status = ?", domain.ArticleStatusPublished)
	}

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&articles).Error

	return articles, total, err
}

// FindByAuthorID 根据作者ID查找文章
func (r *articleRepository) FindByAuthorID(authorID uint, page, pageSize int) ([]*domain.Article, int64, error) {
	var articles []*domain.Article
	var total int64

	query := r.db.Model(&domain.Article{}).
		Where("author_id = ?", authorID).
		Preload("Author")

	// 统计总数
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// 分页查询
	offset := (page - 1) * pageSize
	err := query.Order("created_at DESC").
		Limit(pageSize).
		Offset(offset).
		Find(&articles).Error

	return articles, total, err
}

// Update 更新文章
func (r *articleRepository) Update(article *domain.Article) error {
	return r.db.Save(article).Error
}

// UpdateFields 更新指定字段
func (r *articleRepository) UpdateFields(id uint, fields map[string]interface{}) error {
	return r.db.Model(&domain.Article{}).Where("id = ?", id).Updates(fields).Error
}

// Delete 删除文章
func (r *articleRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Article{}, id).Error
}

// IncrementViewCount 增加浏览次数
func (r *articleRepository) IncrementViewCount(id uint) error {
	return r.db.Model(&domain.Article{}).
		Where("id = ?", id).
		UpdateColumn("view_count", gorm.Expr("view_count + ?", 1)).Error
}
