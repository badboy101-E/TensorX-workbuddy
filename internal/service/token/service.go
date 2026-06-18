package token

import (
	"fmt"
	"time"

	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"api-gateway/internal/service/auth"
)

// Create 创建 API Key
func Create(userID int64, name string, remainQuota int64, models string, expiredDays int) (*models.Token, error) {
	// 生成 API Key
	apiKey, err := auth.GenerateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("生成 API Key 失败")
	}

	// 计算过期时间
	var expiredTime interface{}
	if expiredDays > 0 {
		expiredTime = time.Now().Add(time.Duration(expiredDays) * 24 * time.Hour)
	} else {
		expiredTime = nil
	}

	// 插入数据库
	result, err := database.DB.Exec(
		"INSERT INTO tokens (user_id, key, name, remain_quota, models, expired_time, status) VALUES (?, ?, ?, ?, ?, ?, ?)",
		userID, apiKey, name, remainQuota, models, expiredTime, 1,
	)
	if err != nil {
		return nil, fmt.Errorf("创建 API Key 失败")
	}

	tokenID, _ := result.LastInsertId()

	// 查询新创建的 Token
	token, err := GetByID(tokenID)
	if err != nil {
		return nil, fmt.Errorf("查询 API Key 失败")
	}

	return token, nil
}

// ListByUserID 列出用户的所有 API Key
func ListByUserID(userID int64) ([]models.Token, error) {
	rows, err := database.DB.Query("SELECT id, user_id, key, name, remain_quota, used_quota, models, expired_time, status, created_time FROM tokens WHERE user_id = ? AND status = 1 ORDER BY id DESC", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tokens []models.Token
	for rows.Next() {
		var token models.Token
		err := rows.Scan(&token.ID, &token.UserID, &token.Key, &token.Name, &token.RemainQuota, &token.UsedQuota, &token.Models, &token.ExpiredTime, &token.Status, &token.CreatedTime)
		if err != nil {
			return nil, err
		}
		tokens = append(tokens, token)
	}

	return tokens, nil
}

// GetByID 根据 ID 获取 Token
func GetByID(tokenID int64) (*models.Token, error) {
	var token models.Token
	query := "SELECT id, user_id, key, name, remain_quota, used_quota, models, expired_time, status, created_time FROM tokens WHERE id = ?"
	row := database.DB.QueryRow(query, tokenID)
	err := row.Scan(&token.ID, &token.UserID, &token.Key, &token.Name, &token.RemainQuota, &token.UsedQuota, &token.Models, &token.ExpiredTime, &token.Status, &token.CreatedTime)
	if err != nil {
		return nil, fmt.Errorf("Token 不存在")
	}

	return &token, nil
}

// Delete 删除 API Key
func Delete(userID int64, tokenID string) error {
	// 验证 Token 属于该用户
	var count int
	err := database.DB.QueryRow("SELECT COUNT(*) FROM tokens WHERE id = ? AND user_id = ?", tokenID, userID).Scan(&count)
	if err != nil || count == 0 {
		return fmt.Errorf("Token 不存在")
	}

	_, err = database.DB.Exec("UPDATE tokens SET status = 2 WHERE id = ?", tokenID)
	if err != nil {
		return fmt.Errorf("删除失败")
	}

	return nil
}
