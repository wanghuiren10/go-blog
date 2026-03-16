package main

import (
	"log"

	"go-blog/internal/app"
	"go-blog/internal/domain"
	"go-blog/internal/router"
	"go-blog/pkg/config"
	"go-blog/pkg/database"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. 加载配置
	cfg := config.Load()
	log.Println("✓ 配置加载成功")

	// 2. 设置Gin模式
	gin.SetMode(cfg.Server.Mode)

	// 3. 连接数据库
	db, err := database.NewMySQL(cfg.Database)
	if err != nil {
		log.Fatalf("✗ 数据库连接失败: %v", err)
	}

	// 4. 自动迁移数据库
	if err := db.AutoMigrate(&domain.User{}, &domain.Article{}, &domain.Comment{}); err != nil {
		log.Fatalf("✗ 数据库迁移失败: %v", err)
	}
	log.Println("✓ 数据库迁移成功")

	// 5. 初始化应用（包含所有依赖注入）
	application := app.New(cfg, db)
	log.Println("✓ 应用初始化成功")

	// 6. 创建Gin引擎并设置路由
	r := gin.Default()
	router.Setup(r, application.Handlers, cfg)
	log.Println("✓ 路由设置成功")

	// 7. 启动服务器
	log.Printf("🚀 服务器启动成功，监听地址: http://localhost:%s", cfg.Server.Port)
	if err := r.Run(":" + cfg.Server.Port); err != nil {
		log.Fatalf("✗ 服务器启动失败: %v", err)
	}
}
