package router

import (
	"go-blog/internal/app"
	"go-blog/internal/middleware"
	"go-blog/pkg/config"

	"github.com/gin-gonic/gin"
)

// Setup 设置路由
func Setup(
	r *gin.Engine,
	handlers *app.Handlers,
	cfg *config.Config,
) {
	// 全局中间件
	r.Use(middleware.CORSMiddleware())

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "ok",
		})
	})

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 公开路由 - 认证
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handlers.Auth.Register)
			auth.POST("/login", handlers.Auth.Login)
		}

		// 公开路由 - 文章
		articles := v1.Group("/articles")
		{
			articles.GET("", handlers.Article.List)
			articles.GET("/:id", handlers.Article.GetByID)
			articles.GET("/:article_id/comments", handlers.Comment.GetByArticleID)
		}

		// 受保护的路由 - 需要认证
		protected := v1.Group("")
		protected.Use(middleware.AuthMiddleware(cfg.JWT.Secret))
		{
			// 用户信息
			protected.GET("/profile", handlers.Auth.GetProfile)

			// 文章管理
			protected.POST("/articles", handlers.Article.Create)
			protected.PUT("/articles/:id", handlers.Article.Update)
			protected.DELETE("/articles/:id", handlers.Article.Delete)
			protected.GET("/my-articles", handlers.Article.GetMyArticles)

			// 评论管理
			protected.POST("/comments", handlers.Comment.Create)
			protected.PUT("/comments/:id", handlers.Comment.Update)
			protected.DELETE("/comments/:id", handlers.Comment.Delete)
			protected.GET("/my-comments", handlers.Comment.GetMyComments)
		}
	}
}
