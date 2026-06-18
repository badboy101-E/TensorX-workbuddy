package router

import (
	"github.com/gin-gonic/gin"
	"api-gateway/internal/handler"
	"api-gateway/internal/middleware"
)

func RegisterRoutes(r *gin.Engine) {
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		auth := v1.Group("/auth")
		{
			auth.POST("/register", handler.Register)
			auth.POST("/login", handler.Login)
			auth.GET("/me", handler.GetCurrentUser)
		}

		authenticated := v1.Group("")
		authenticated.Use(middleware.JWTAuth())
		{
			authenticated.GET("/tokens", handler.ListTokens)
			authenticated.POST("/tokens", handler.CreateToken)
			authenticated.DELETE("/tokens/:id", handler.DeleteToken)

			// 用户查询自己的日志
			authenticated.GET("/logs", handler.ListMyLogs)
		}

		admin := v1.Group("/admin")
		admin.Use(middleware.JWTAuth(), middleware.AdminAuth())
		{
			admin.GET("/users", handler.ListUsers)
			admin.GET("/users/:id", handler.GetUser)
			admin.PUT("/users/:id", handler.UpdateUser)

			admin.GET("/channels", handler.ListChannels)
			admin.POST("/channels", handler.CreateChannel)
			admin.PUT("/channels/:id", handler.UpdateChannel)
			admin.DELETE("/channels/:id", handler.DeleteChannel)

			// 日志查询和统计
			admin.GET("/logs", handler.ListLogs)
			admin.GET("/stats/overview", handler.GetStatsOverview)
			admin.GET("/stats/daily", handler.GetStatsDaily)
		}
	}

	relay := r.Group("/v1")
	relay.Use(middleware.TokenAuth())
	{
		relay.POST("/chat/completions", handler.ChatCompletions)
		relay.GET("/models", handler.ListModels)
	}
}
