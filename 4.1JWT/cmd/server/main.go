// JWT 阶段入口：在 4.project CRUD 之上补上注册登录、bcrypt、JWT 与鉴权中间件。
//
// 启动前请先：cd 4.1JWT && docker compose up -d（若 4.project 的 MySQL 已在跑可跳过）
// 可选演示数据：set SEED=true（Windows）或 export SEED=true（Linux/macOS）
//
// 运行：go run ./cmd/server
package main

import (
	"log"
	"strings"

	"go_learn/jwt/internal/auth"
	"go_learn/jwt/internal/config"
	"go_learn/jwt/internal/database"
	"go_learn/jwt/internal/handler"
	"go_learn/jwt/internal/repository"
	"go_learn/jwt/internal/router"
	"go_learn/jwt/internal/service"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()
	gin.SetMode(cfg.GinMode)

	if strings.Contains(cfg.JWT.Secret, "change-me") {
		log.Println("[warn] 正在使用开发默认 JWT_SECRET，生产环境必须换成足够长的随机串")
	}

	// 1. 连接数据库
	db, err := database.Connect(cfg.Database)
	if err != nil {
		log.Fatalf("数据库连接失败: %v", err)
	}

	// 2. 自动迁移建表（会给 users 补 password_hash 列）
	if err := database.AutoMigrate(db); err != nil {
		log.Fatalf("AutoMigrate 失败: %v", err)
	}

	// 3. 可选：插入演示数据（alice / bob ，密码 password123）
	if cfg.Seed {
		if err := database.Seed(db); err != nil {
			log.Fatalf("Seed 失败: %v", err)
		}
	}

	// 4. 依赖组装：JWT Manager → Repository → Service → Handler
	jwtMgr := auth.NewManager(cfg.JWT.Secret, cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)

	userRepo := repository.NewUserRepository(db)
	articleRepo := repository.NewArticleRepository(db)
	todoRepo := repository.NewTodoRepository(db)

	authSvc := service.NewAuthService(userRepo, jwtMgr)
	userSvc := service.NewUserService(userRepo)
	articleSvc := service.NewArticleService(articleRepo, userRepo)
	todoSvc := service.NewTodoService(todoRepo, userRepo)

	authH := handler.NewAuthHandler(authSvc)
	userH := handler.NewUserHandler(userSvc)
	articleH := handler.NewArticleHandler(articleSvc)
	todoH := handler.NewTodoHandler(todoSvc)

	// 5. 注册路由并启动
	r := router.Setup(jwtMgr, authH, userH, articleH, todoH)
	addr := ":" + cfg.Port
	log.Printf("服务启动于 http://localhost%s （API 前缀 /api/v1）", addr)
	log.Printf("JWT Access TTL=%s Refresh TTL=%s", cfg.JWT.AccessTTL, cfg.JWT.RefreshTTL)
	if err := r.Run(addr); err != nil {
		log.Fatalf("服务异常退出: %v", err)
	}
}
