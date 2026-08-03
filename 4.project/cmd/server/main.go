// 综合 REST API 项目入口：第一阶段实现 User / Article / Todo 的 GORM + MySQL CRUD。
//
// 启动前请先：cd 4.project && docker compose up -d
// 可选演示数据：set SEED=true（Windows）或 export SEED=true（Linux/macOS）
//
// 运行：go run ./cmd/server
package main

import (
	"log"

	"go_learn/project/internal/config"
	"go_learn/project/internal/database"
	"go_learn/project/internal/handler"
	"go_learn/project/internal/repository"
	"go_learn/project/internal/router"
	"go_learn/project/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	// 1. 连接数据库
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 2. 自动迁移建表
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("AutoMigrate 失败: %v", err)
	}

	// 3. 可选：插入演示数据
	if cfg.Seed {
		if err := database.Seed(db); err != nil {
			log.Fatalf("Seed 失败: %v", err)
		}
	}

	// 4. 依赖组装：Repository → Service → Handler（手动 DI，第二阶段可抽象）
	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	userSvc := service.NewUserService(userRepo)
	articleSvc := service.NewArticleService(articleRepo, userRepo)
	todoSvc := service.NewTodoService(todoRepo, userRepo)

	userH := handler.NewUserHandler(userSvc)
	articleH := handler.NewArticleHandler(articleSvc)
	todoH := handler.NewTodoHandler(todoSvc)

	// 5. 注册路由并启动
	r := router.Setup(userH, articleH, todoH)
	addr := ":" + cfg.Port
	log.Printf("服务启动于 http://localhost%s （API 前缀 /api/v1）", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务异常退出: %v", err)
	}
}
