package service

import (
	"errors"
	"go-blog/internal/domain"
	"go-blog/internal/dto"
	"go-blog/internal/repository"

	"gorm.io/gorm"
)

// CommentService 评论服务接口
type CommentService interface {
	Create(userID uint, req *dto.CreateCommentRequest) (*dto.CommentResponse, error)
	GetByID(id uint) (*dto.CommentResponse, error)
	GetByArticleID(articleID uint, page, pageSize int) (*dto.CommentListResponse, error)
	GetByUserID(userID uint, page, pageSize int) (*dto.CommentListResponse, error)
	Update(id, userID uint, req *dto.UpdateCommentRequest) (*dto.CommentResponse, error)
	Delete(id, userID uint) error
}

// commentService 评论服务实现
type commentService struct {
	commentRepo repository.CommentRepository
	articleRepo repository.ArticleRepository
}

// NewCommentService 创建评论服务
func NewCommentService(commentRepo repository.CommentRepository, articleRepo repository.ArticleRepository) CommentService {
	return &commentService{
		commentRepo: commentRepo,
		articleRepo: articleRepo,
	}
}

// Create 创建评论
func (s *commentService) Create(userID uint, req *dto.CreateCommentRequest) (*dto.CommentResponse, error) {
	// 检查文章是否存在
	article, err := s.articleRepo.FindByID(req.ArticleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}

	// 检查文章是否已发布（只有已发布的文章可以评论）
	if article.Status != domain.ArticleStatusPublished {
		return nil, errors.New("文章未发布，无法评论")
	}

	// 如果存在父评论ID，检查父评论是否存在
	if req.ParentID != nil {
		parentComment, err := s.commentRepo.FindByID(*req.ParentID)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, errors.New("父评论不存在")
			}
			return nil, err
		}
		// 确保父评论属于同一篇文章
		if parentComment.ArticleID != req.ArticleID {
			return nil, errors.New("父评论不属于该文章")
		}
	}

	// 创建评论
	comment := &domain.Comment{
		Content:   req.Content,
		ArticleID: req.ArticleID,
		UserID:    userID,
		ParentID:  req.ParentID,
	}

	if err := s.commentRepo.Create(comment); err != nil {
		return nil, errors.New("创建评论失败")
	}

	// 重新加载评论（包含关联信息）
	comment, err = s.commentRepo.FindByID(comment.ID)
	if err != nil {
		return nil, err
	}

	return s.toCommentResponse(comment), nil
}

// GetByID 根据ID获取评论
func (s *commentService) GetByID(id uint) (*dto.CommentResponse, error) {
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("评论不存在")
		}
		return nil, err
	}

	return s.toCommentResponse(comment), nil
}

// GetByArticleID 获取文章评论列表
func (s *commentService) GetByArticleID(articleID uint, page, pageSize int) (*dto.CommentListResponse, error) {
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

	// 检查文章是否存在
	_, err := s.articleRepo.FindByID(articleID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("文章不存在")
		}
		return nil, err
	}

	// 查询评论
	comments, total, err := s.commentRepo.FindByArticleID(articleID, page, pageSize)
	if err != nil {
		return nil, errors.New("查询评论失败")
	}

	// 转换为响应
	list := make([]dto.CommentResponse, 0, len(comments))
	for _, comment := range comments {
		list = append(list, *s.toCommentResponse(comment))
	}

	return &dto.CommentListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// GetByUserID 获取用户的评论列表
func (s *commentService) GetByUserID(userID uint, page, pageSize int) (*dto.CommentListResponse, error) {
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

	// 查询评论
	comments, total, err := s.commentRepo.FindByUserID(userID, page, pageSize)
	if err != nil {
		return nil, errors.New("查询评论失败")
	}

	// 转换为响应
	list := make([]dto.CommentResponse, 0, len(comments))
	for _, comment := range comments {
		list = append(list, *s.toCommentResponse(comment))
	}

	return &dto.CommentListResponse{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}

// Update 更新评论
func (s *commentService) Update(id, userID uint, req *dto.UpdateCommentRequest) (*dto.CommentResponse, error) {
	// 查询评论
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, errors.New("评论不存在")
		}
		return nil, err
	}

	// 权限检查：只有评论作者可以修改
	if comment.UserID != userID {
		return nil, errors.New("无权修改此评论")
	}

	// 更新内容
	comment.Content = req.Content

	// 保存
	if err := s.commentRepo.Update(comment); err != nil {
		return nil, errors.New("更新评论失败")
	}

	return s.toCommentResponse(comment), nil
}

// Delete 删除评论
func (s *commentService) Delete(id, userID uint) error {
	// 查询评论
	comment, err := s.commentRepo.FindByID(id)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("评论不存在")
		}
		return err
	}

	// 获取文章作者ID
	article, err := s.articleRepo.FindByID(comment.ArticleID)
	if err != nil {
		return err
	}

	// 权限检查：评论作者或文章作者可以删除
	if !comment.CanDelete(userID, article.AuthorID) {
		return errors.New("无权删除此评论")
	}

	// 删除评论（级联删除回复）
	if err := s.commentRepo.Delete(id); err != nil {
		return errors.New("删除评论失败")
	}

	return nil
}

// toCommentResponse 转换为评论响应
func (s *commentService) toCommentResponse(comment *domain.Comment) *dto.CommentResponse {
	resp := &dto.CommentResponse{
		ID:        comment.ID,
		Content:   comment.Content,
		ArticleID: comment.ArticleID,
		UserID:    comment.UserID,
		ParentID:  comment.ParentID,
		CreatedAt: comment.CreatedAt.Format("2006-01-02 15:04:05"),
		UpdatedAt: comment.UpdatedAt.Format("2006-01-02 15:04:05"),
	}

	// 添加用户信息
	if comment.User != nil {
		resp.User = &dto.CommentUserInfo{
			ID:       comment.User.ID,
			Username: comment.User.Username,
			Nickname: comment.User.Nickname,
			Avatar:   comment.User.Avatar,
		}
	}

	// 添加回复列表
	if len(comment.Replies) > 0 {
		resp.Replies = make([]dto.CommentResponse, 0, len(comment.Replies))
		for _, reply := range comment.Replies {
			replyResp := dto.CommentResponse{
				ID:        reply.ID,
				Content:   reply.Content,
				ArticleID: reply.ArticleID,
				UserID:    reply.UserID,
				ParentID:  reply.ParentID,
				CreatedAt: reply.CreatedAt.Format("2006-01-02 15:04:05"),
				UpdatedAt: reply.UpdatedAt.Format("2006-01-02 15:04:05"),
			}
			if reply.User != nil {
				replyResp.User = &dto.CommentUserInfo{
					ID:       reply.User.ID,
					Username: reply.User.Username,
					Nickname: reply.User.Nickname,
					Avatar:   reply.User.Avatar,
				}
			}
			resp.Replies = append(resp.Replies, replyResp)
		}
	}

	return resp
}
