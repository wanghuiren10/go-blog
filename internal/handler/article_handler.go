package handler

import (
	"strconv"

	"go-blog/internal/dto"
	"go-blog/internal/service"
	"go-blog/pkg/response"

	"github.com/gin-gonic/gin"
)

// ArticleHandler 文章处理器
type ArticleHandler struct {
	articleService service.ArticleService
}

// NewArticleHandler 创建文章处理器
func NewArticleHandler(articleService service.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		articleService: articleService,
	}
}

// Create 创建文章
// @Summary 创建文章
// @Tags 文章
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateArticleRequest true "文章信息"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/articles [post]
func (h *ArticleHandler) Create(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	var req dto.CreateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	article, err := h.articleService.Create(userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "创建文章成功", article)
}

// List 文章列表
// @Summary 获取文章列表
// @Tags 文章
// @Produce json
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Param status query string false "状态筛选"
// @Success 200 {object} response.Response{data=dto.ArticleListResponse}
// @Router /api/v1/articles [get]
func (h *ArticleHandler) List(c *gin.Context) {
	var req dto.ArticleListRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	// 获取当前用户ID（如果已登录）
	userID, _ := c.Get("user_id")
	var uid uint
	if userID != nil {
		uid = userID.(uint)
	}

	articles, err := h.articleService.List(&req, uid)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, articles)
}

// GetByID 获取文章详情
// @Summary 获取文章详情
// @Tags 文章
// @Produce json
// @Param id path int true "文章ID"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/articles/{id} [get]
func (h *ArticleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的文章ID")
		return
	}

	article, err := h.articleService.GetByID(uint(id), true)
	if err != nil {
		response.NotFound(c, err.Error())
		return
	}

	response.Success(c, article)
}

// Update 更新文章
// @Summary 更新文章
// @Tags 文章
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "文章ID"
// @Param request body dto.UpdateArticleRequest true "更新信息"
// @Success 200 {object} response.Response{data=dto.ArticleResponse}
// @Router /api/v1/articles/{id} [put]
func (h *ArticleHandler) Update(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的文章ID")
		return
	}

	var req dto.UpdateArticleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	article, err := h.articleService.Update(uint(id), userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "更新文章成功", article)
}

// Delete 删除文章
// @Summary 删除文章
// @Tags 文章
// @Produce json
// @Security Bearer
// @Param id path int true "文章ID"
// @Success 200 {object} response.Response
// @Router /api/v1/articles/{id} [delete]
func (h *ArticleHandler) Delete(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的文章ID")
		return
	}

	if err := h.articleService.Delete(uint(id), userID.(uint)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "删除文章成功", nil)
}

// GetMyArticles 获取我的文章
// @Summary 获取我的文章列表
// @Tags 文章
// @Produce json
// @Security Bearer
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Response{data=dto.ArticleListResponse}
// @Router /api/v1/my-articles [get]
func (h *ArticleHandler) GetMyArticles(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	articles, err := h.articleService.GetMyArticles(userID.(uint), page, pageSize)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, articles)
}
