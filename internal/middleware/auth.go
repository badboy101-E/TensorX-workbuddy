package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"api-gateway/internal/service/auth"
)

// JWTAuth JWT 认证中间件
func JWTAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供认证令牌"})
			c.Abort()
			return
		}

		// 解析 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "认证格式错误"})
			c.Abort()
			return
		}

		// 验证 Token
		claims, err := auth.ValidateToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "认证失败"})
			c.Abort()
			return
		}

		// 将用户信息存入上下文
		c.Set("user_id", claims.UserID)
		c.Set("username", claims.Username)
		c.Set("role", claims.Role)
		c.Next()
	}
}

// AdminAuth 管理员权限中间件
func AdminAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetInt("role")
		if role < 1 {
			c.JSON(http.StatusForbidden, gin.H{"error": "无权限"})
			c.Abort()
			return
		}
		c.Next()
	}
}

// TokenAuth API Key 认证中间件（用于转发接口）
func TokenAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 从 Header 或 Query 参数获取 API Key
		apiKey := c.GetHeader("Authorization")
		if apiKey == "" {
			apiKey = c.Query("api_key")
		} else {
			// 去掉 "Bearer " 前缀
			apiKey = strings.TrimPrefix(apiKey, "Bearer ")
		}

		if apiKey == "" {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "未提供 API Key"})
			c.Abort()
			return
		}

		// 验证 API Key
		token, err := auth.ValidateAPIKey(apiKey)
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "无效的 API Key"})
			c.Abort()
			return
		}

		// Token 过期时间检查
		if token.ExpiredTime.Valid && token.ExpiredTime.Time.Before(time.Now()) {
			c.JSON(http.StatusUnauthorized, gin.H{"error": "API Key 已过期"})
			c.Abort()
			return
		}

		// 将 Token 信息存入上下文
		c.Set("token_id", token.ID)
		c.Set("user_id", token.UserID)
		c.Set("token_name", token.Name)
		c.Set("remain_quota", token.RemainQuota)
		c.Set("unlimited_quota", token.UnlimitedQuota)
		c.Set("token_models", token.Models)
		c.Next()
	}
}

// CORS 跨域中间件
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
		c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
		c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Authorization")
		c.Writer.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")

		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}

		c.Next()
	}
}
