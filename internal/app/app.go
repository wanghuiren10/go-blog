package app

import (
	"go-blog/internal/handler"
	"go-blog/internal/repository"
	"go-blog/internal/service"
	"go-blog/pkg/config"

	"gorm.io/gorm"
)

// Application 应用容器，统一管理所有依赖
type Application struct {
	Config   *config.Config
	DB       *gorm.DB
	Handlers *Handlers
}

// Handlers 处理器集合
type Handlers struct {
	Auth    *handler.AuthHandler
	Article *handler.ArticleHandler
	Comment *handler.CommentHandler
}

// New 创建应用实例，完成所有依赖的初始化
func New(cfg *config.Config, db *gorm.DB) *Application {
	app := &Application{
		Config: cfg,
		DB:     db,
	}

	// 初始化所有层
	app.initHandlers()

	return app
}

// initHandlers 初始化处理器层（包含 Repository 和 Service 的创建）
func (a *Application) initHandlers() {
	// ========== Repository 层 ==========
	userRepo := repository.NewUserRepository(a.DB)
	articleRepo := repository.NewArticleRepository(a.DB)
	commentRepo := repository.NewCommentRepository(a.DB)

	// ========== Service 层 ==========
	authService := service.NewAuthService(userRepo, a.Config.JWT.Secret, a.Config.JWT.ExpireTime)
	articleService := service.NewArticleService(articleRepo, userRepo)
	commentService := service.NewCommentService(commentRepo, articleRepo)

	// ========== Handler 层 ==========
	a.Handlers = &Handlers{
		Auth:    handler.NewAuthHandler(authService),
		Article: handler.NewArticleHandler(articleService),
		Comment: handler.NewCommentHandler(commentService),
	}
}
