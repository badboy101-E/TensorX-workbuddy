package main

import (
	"fmt"
	"log"

	"api-gateway/internal/config"
	"api-gateway/internal/database"
	"api-gateway/internal/middleware"
	"api-gateway/internal/router"
	"github.com/gin-gonic/gin"
)

func main() {
	// 初始化配置
	config.Init()

	// 初始化数据库
	if err := database.Init(); err != nil {
		log.Fatalf("数据库初始化失败: %v", err)
	}
	defer database.Close()

	// 设置 Gin 模式
	if config.Cfg.GinMode != "debug" {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建路由
	r := gin.Default()
	r.Use(middleware.CORS())
	r.Use(gin.Recovery())

	// 注册路由
	router.RegisterRoutes(r)

	// 静态文件服务（前端页面）
	r.Static("/web/shared", "./web/shared")
	r.Static("/web/user", "./web/user")
	r.Static("/web/admin", "./web/admin")

	// SPA 路由：根路径指向用户端首页
	r.GET("/", func(c *gin.Context) {
		c.File("./web/user/index.html")
	})

	// 启动服务器
	port := config.Cfg.ServerPort
	fmt.Printf("🚀 API Gateway 启动成功，监听端口: %s\n", port)
	if err := r.Run(":" + port); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
