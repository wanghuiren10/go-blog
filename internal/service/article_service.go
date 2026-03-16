package service

import (
	"errors"
	"go-blog/internal/domain"
	"go-blog/internal/dto"
	"go-blog/internal/repository"

	"gorm.io/gorm"
)

// ArticleService 文章服务接口
type ArticleService interface {
	Create(authorID uint, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error)
	GetByID(id uint, incrementView bool) (*dto.ArticleResponse, error)
	List(req *dto.ArticleListRequest, userID uint) (*dto.ArticleListResponse, error)
	Update(id, authorID uint, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error)
	Delete(id, authorID uint) error
	GetMyArticles(authorID uint, page, pageSize int) (*dto.ArticleListResponse, error)
}

// articleService 文章服务实现
type articleService struct {
	articleRepo repository.ArticleRepository
	userRepo    repository.UserRepository
}

// NewArticleService 创建文章服务
func NewArticleService(articleRepo repository.ArticleRepository, userRepo repository.UserRepository) ArticleService {
	return &articleService{
		articleRepo: articleRepo,
		userRepo:    userRepo,
	}
}

// Create 创建文章
func (s *articleService) Create(authorID uint, req *dto.CreateArticleRequest) (*dto.ArticleResponse, error) {
	// 设置默认状态
	status := req.Status
	if status == "" {
		status = domain.ArticleStatusDraft
	}

	// 验证状态
	if status != domain.ArticleStatusDraft && status != domain.ArticleStatusPublished {
		return nil, errors.New("状态必须是 'draft' 或 'published'")
	}

	// 创建文章
	article := &domain.Article{
		Title:    req.Title,
		Content:  req.Content,
		Summary:  req.Summary,
		Cover:    req.Cover,
		AuthorID: authorID,
		Status:   status,
	}

	if err := s.articleRepo.Create(article); err != nil {
		return nil, errors.New("创建文章失败")
	}

	// 加载作者信息
	article, err := s.articleRepo.FindByIDWithAuthor(article.ID)
	if err != nil {
		return nil, err
	}

	return s.toArticleResponse(article), nil
}

// GetByID 获取文章详情
func (s *articleService) GetByID(id uint, incrementView bool) (*dto.ArticleResponse, error) {
	article, err := s.articleRepo.FindByIDWithAuthor(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}

	// 增加浏览次数
	if incrementView {
		_ = s.articleRepo.IncrementViewCount(id)
		article.ViewCount++
	}

	return s.toArticleResponse(article), nil
}

// List 获取文章列表
func (s *articleService) List(req *dto.ArticleListRequest, userID uint) (*dto.ArticleListResponse, error) {
	// 设置默认分页
	page := req.Page
	if page < 1 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 查询文章
	articles, total, err := s.articleRepo.FindAll(page, pageSize, req.Status, userID)
	if err != nil {
		return nil, errors.New("查询文章失败")
	}

	// 转换为响应
	list := make([]*dto.ArticleResponse, 0, len(articles))
	for _, article := range articles {
		list = append(list, s.toArticleResponse(article))
	}

	return &dto.ArticleListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// Update 更新文章
func (s *articleService) Update(id, authorID uint, req *dto.UpdateArticleRequest) (*dto.ArticleResponse, error) {
	// 查询文章
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}

	// 权限检查
	if article.AuthorID != authorID {
		return nil, errors.New("无权修改此文章")
	}

	// 构建更新字段
	updates := make(map[string]interface{})
	if req.Title != "" {
		updates["title"] = req.Title
	}
	if req.Content != "" {
		updates["content"] = req.Content
	}
	if req.Summary != "" {
		updates["summary"] = req.Summary
	}
	if req.Cover != "" {
		updates["cover"] = req.Cover
	}
	if req.Status != "" {
		if req.Status != domain.ArticleStatusDraft && req.Status != domain.ArticleStatusPublished {
			return nil, errors.New("状态必须是 'draft' 或 'published'")
		}
		updates["status"] = req.Status
	}

	// 更新文章
	if err := s.articleRepo.UpdateFields(id, updates); err != nil {
		return nil, errors.New("更新文章失败")
	}

	// 重新加载
	article, err = s.articleRepo.FindByIDWithAuthor(id)
	if err != nil {
		return nil, err
	}

	return s.toArticleResponse(article), nil
}

// Delete 删除文章
func (s *articleService) Delete(id, authorID uint) error {
	// 查询文章
	article, err := s.articleRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("文章不存在")
		}
		return err
	}

	// 权限检查
	if article.AuthorID != authorID {
		return errors.New("无权删除此文章")
	}

	// 删除文章
	if err := s.articleRepo.Delete(id); err != nil {
		return errors.New("删除文章失败")
	}

	return nil
}

// GetMyArticles 获取我的文章
func (s *articleService) GetMyArticles(authorID uint, page, pageSize int) (*dto.ArticleListResponse, error) {
	// 设置默认分页
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 10
	}
	if pageSize > 100 {
		pageSize = 100
	}

	// 查询文章
	articles, total, err := s.articleRepo.FindByAuthorID(authorID, page, pageSize)
	if err != nil {
		return nil, errors.New("查询文章失败")
	}

	// 转换为响应
	list := make([]*dto.ArticleResponse, 0, len(articles))
	for _, article := range articles {
		list = append(list, s.toArticleResponse(article))
	}

	return &dto.ArticleListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// toArticleResponse 转换为文章响应
func (s *articleService) toArticleResponse(article *domain.Article) *dto.ArticleResponse {
	resp := &dto.ArticleResponse{
		ID:        article.ID,
		Title:     article.Title,
		Content:   article.Content,
		Summary:   article.Summary,
		Cover:     article.Cover,
		AuthorID:  article.AuthorID,
		ViewCount: article.ViewCount,
		Status:    article.Status,
		CreatedAt: article.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: article.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	// 添加作者信息
	if article.Author != nil {
		resp.Author = &dto.AuthorInfo{
			ID:       article.Author.ID,
			Username: article.Author.Username,
			Nickname: article.Author.Nickname,
			Avatar:   article.Author.Avatar,
		}
	}

	return resp
}
