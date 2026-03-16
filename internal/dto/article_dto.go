package dto

// CreateArticleRequest 创建文章请求
type CreateArticleRequest struct {
	Title   string `json:"title" binding:"required,min=1,max=200"`
	Content string `json:"content" binding:"required"`
	Summary string `json:"summary"`
	Cover   string `json:"cover"`
	Status  string `json:"status"`
}

// UpdateArticleRequest 更新文章请求
type UpdateArticleRequest struct {
	Title   string `json:"title" binding:"omitempty,min=1,max=200"`
	Content string `json:"content"`
	Summary string `json:"summary"`
	Cover   string `json:"cover"`
	Status  string `json:"status"`
}

// ArticleListRequest 文章列表请求
type ArticleListRequest struct {
	Page     int    `form:"page" binding:"omitempty,min=1"`
	PageSize int    `form:"page_size" binding:"omitempty,min=1,max=100"`
	Status   string `form:"status"`
}

// ArticleResponse 文章响应
type ArticleResponse struct {
	ID        uint        `json:"id"`
	Title     string      `json:"title"`
	Content   string      `json:"content"`
	Summary   string      `json:"summary"`
	Cover     string      `json:"cover"`
	AuthorID  uint        `json:"author_id"`
	Author    *AuthorInfo `json:"author,omitempty"`
	ViewCount int         `json:"view_count"`
	Status    string      `json:"status"`
	CreatedAt string      `json:"created_at"`
	UpdatedAt string      `json:"updated_at"`
}

// AuthorInfo 作者信息
type AuthorInfo struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// ArticleListResponse 文章列表响应
type ArticleListResponse struct {
	List     []*ArticleResponse `json:"list"`
	Total    int64              `json:"total"`
	Page     int                `json:"page"`
	PageSize int                `json:"page_size"`
}
