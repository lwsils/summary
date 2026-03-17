package main

import (
	"log"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/lizhiwei/summary/internal/app"
	"github.com/lizhiwei/summary/internal/config"
	"github.com/lizhiwei/summary/internal/database"
	custommiddleware "github.com/lizhiwei/summary/internal/middleware"
)

func main() {
	// 加载配置
	config.Load()
	log.Println("✓ Configuration loaded")

	// 初始化数据库连接
	if err := database.Init(); err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer database.Close()
	log.Println("✓ Database connection established")

	// 初始化依赖注入容器（会在内部初始化Ent）
	container, err := app.NewContainer()
	if err != nil {
		log.Fatalf("Failed to initialize container: %v", err)
	}
	log.Println("✓ Dependency injection container initialized")

	// 初始化Echo
	e := echo.New()
	e.HideBanner = true

	// 中间件
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(custommiddleware.CORS())

	// 静态文件服务
	e.Static("/uploads", "uploads")

	// 设置路由
	app.SetupRoutes(e, container)
	log.Println("✓ Routes registered")

	// 启动服务器
	port := ":" + config.AppConfig.Server.Port
	log.Printf("🚀 Server starting on port %s", port)
	log.Printf("📚 API: http://localhost%s/api", port)
	log.Printf("📁 Uploads: http://localhost%s/uploads", port)

	if err := e.Start(port); err != nil {
		log.Fatal(err)
	}
}
