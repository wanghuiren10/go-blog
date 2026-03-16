package dto

// CreateCommentRequest 创建评论请求
type CreateCommentRequest struct {
	Content   string `json:"content" binding:"required,min=1,max=1000"` // 评论内容，1-1000字符
	ArticleID uint   `json:"article_id" binding:"required"`             // 文章ID
	ParentID  *uint  `json:"parent_id,omitempty"`                       // 父评论ID（回复时使用）
}

// UpdateCommentRequest 更新评论请求
type UpdateCommentRequest struct {
	Content string `json:"content" binding:"required,min=1,max=1000"`
}

// CommentResponse 评论响应
type CommentResponse struct {
	ID        uint              `json:"id"`
	Content   string            `json:"content"`
	ArticleID uint              `json:"article_id"`
	UserID    uint              `json:"user_id"`
	User      *CommentUserInfo  `json:"user,omitempty"`
	ParentID  *uint             `json:"parent_id,omitempty"`
	Replies   []CommentResponse `json:"replies,omitempty"`
	CreatedAt string            `json:"created_at"`
	UpdatedAt string            `json:"updated_at"`
}

// CommentUserInfo 评论用户信息（简化版）
type CommentUserInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// CommentListResponse 评论列表响应
type CommentListResponse struct {
	List     []CommentResponse `json:"list"`
	Total    int64             `json:"total"`
	Page     int               `json:"page"`
	PageSize int               `json:"page_size"`
}
