package auth

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
	"api-gateway/internal/config"
	"api-gateway/internal/database"
	"api-gateway/internal/models"
)

// Claims JWT 声明
type Claims struct {
	UserID   int64  `json:"user_id"`
	Username string `json:"username"`
	Role     int    `json:"role"`
	jwt.RegisteredClaims
}

// HashPassword 密码加密
func HashPassword(password string) (string, error) {
	bytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	return string(bytes), err
}

// CheckPassword 验证密码
func CheckPassword(password, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GenerateJWT 生成 JWT Token
func GenerateJWT(user *models.User) (string, error) {
	claims := Claims{
		UserID:   user.ID,
		Username: user.Username,
		Role:     user.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Duration(config.Cfg.JWTExpire) * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString([]byte(config.Cfg.JWTSecret))
}

// ValidateToken 验证 JWT Token
func ValidateToken(tokenString string) (*Claims, error) {
	token, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(config.Cfg.JWTSecret), nil
	})

	if err != nil {
		return nil, err
	}

	if claims, ok := token.Claims.(*Claims); ok && token.Valid {
		return claims, nil
	}

	return nil, fmt.Errorf("无效的 Token")
}

// GenerateAPIKey 生成 API Key（sk- + 48位随机字符）
func GenerateAPIKey() (string, error) {
	bytes := make([]byte, 24)
	if _, err := rand.Read(bytes); err != nil {
		return "", err
	}
	return "sk-" + hex.EncodeToString(bytes), nil
}

// ValidateAPIKey 验证 API Key
func ValidateAPIKey(apiKey string) (*models.Token, error) {
	var token models.Token
	var user models.User

	query := `
		SELECT t.id, t.user_id, t.key, t.name, t.remain_quota, t.used_quota, t.unlimited_quota, t.status,
		       u.id, u.username, u.role, u.quota, u.used_quota, u.status
		FROM tokens t
		JOIN users u ON t.user_id = u.id
		WHERE t.key = ? AND t.status = 1 AND u.status = 1
	`

	row := database.DB.QueryRow(query, apiKey)
	err := row.Scan(
		&token.ID, &token.UserID, &token.Key, &token.Name, &token.RemainQuota, &token.UsedQuota, &token.UnlimitedQuota, &token.Status,
		&user.ID, &user.Username, &user.Role, &user.Quota, &user.UsedQuota, &user.Status,
	)

	if err != nil {
		return nil, fmt.Errorf("无效的 API Key")
	}

	// 检查额度
	if !token.UnlimitedQuota && token.RemainQuota <= 0 {
		return nil, fmt.Errorf("API Key 额度不足")
	}

	return &token, nil
}

// GetUserByID 根据 ID 获取用户
func GetUserByID(userID int64) (*models.User, error) {
	var user models.User
	query := "SELECT id, username, email, role, quota, used_quota, created_time, status FROM users WHERE id = ?"
	row := database.DB.QueryRow(query, userID)
	err := row.Scan(&user.ID, &user.Username, &user.Email, &user.Role, &user.Quota, &user.UsedQuota, &user.CreatedTime, &user.Status)
	if err != nil {
		return nil, err
	}
	return &user, nil
}
