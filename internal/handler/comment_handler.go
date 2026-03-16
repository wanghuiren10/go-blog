package handler

import (
	"strconv"

	"go-blog/internal/dto"
	"go-blog/internal/service"
	"go-blog/pkg/response"

	"github.com/gin-gonic/gin"
)

// CommentHandler 评论处理器
type CommentHandler struct {
	commentService service.CommentService
}

// NewCommentHandler 创建评论处理器
func NewCommentHandler(commentService service.CommentService) *CommentHandler {
	return &CommentHandler{
		commentService: commentService,
	}
}

// Create 创建评论
// @Summary 创建评论
// @Tags 评论
// @Accept json
// @Produce json
// @Security Bearer
// @Param request body dto.CreateCommentRequest true "评论信息"
// @Success 200 {object} response.Response{data=dto.CommentResponse}
// @Router /api/v1/comments [post]
func (h *CommentHandler) Create(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	var req dto.CreateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	comment, err := h.commentService.Create(userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "评论创建成功", comment)
}

// GetByArticleID 获取文章评论列表
// @Summary 获取文章评论列表
// @Tags 评论
// @Produce json
// @Param article_id path int true "文章ID"
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Response{data=dto.CommentListResponse}
// @Router /api/v1/articles/{article_id}/comments [get]
func (h *CommentHandler) GetByArticleID(c *gin.Context) {
	articleID, err := strconv.ParseUint(c.Param("article_id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的文章ID")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	comments, err := h.commentService.GetByArticleID(uint(articleID), page, pageSize)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.Success(c, comments)
}

// GetMyComments 获取我的评论列表
// @Summary 获取我的评论列表
// @Tags 评论
// @Produce json
// @Security Bearer
// @Param page query int false "页码"
// @Param page_size query int false "每页数量"
// @Success 200 {object} response.Response{data=dto.CommentListResponse}
// @Router /api/v1/my-comments [get]
func (h *CommentHandler) GetMyComments(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "10"))

	comments, err := h.commentService.GetByUserID(userID.(uint), page, pageSize)
	if err != nil {
		response.InternalServerError(c, err.Error())
		return
	}

	response.Success(c, comments)
}

// Update 更新评论
// @Summary 更新评论
// @Tags 评论
// @Accept json
// @Produce json
// @Security Bearer
// @Param id path int true "评论ID"
// @Param request body dto.UpdateCommentRequest true "更新信息"
// @Success 200 {object} response.Response{data=dto.CommentResponse}
// @Router /api/v1/comments/{id} [put]
func (h *CommentHandler) Update(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的评论ID")
		return
	}

	var req dto.UpdateCommentRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	comment, err := h.commentService.Update(uint(id), userID.(uint), &req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "评论更新成功", comment)
}

// Delete 删除评论
// @Summary 删除评论
// @Tags 评论
// @Produce json
// @Security Bearer
// @Param id path int true "评论ID"
// @Success 200 {object} response.Response
// @Router /api/v1/comments/{id} [delete]
func (h *CommentHandler) Delete(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		response.Unauthorized(c, "用户未认证")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "无效的评论ID")
		return
	}

	if err := h.commentService.Delete(uint(id), userID.(uint)); err != nil {
		response.BadRequest(c, err.Error())
		return
	}

	response.SuccessWithMessage(c, "评论删除成功", nil)
}
