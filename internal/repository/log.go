package repository

import (
	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"fmt"
	"strings"
	"time"
)

// CreateLog 创建请求日志，返回插入ID
func CreateLog(log *models.Log) (int64, error) {
	result, err := database.DB.Exec(
		"INSERT INTO logs (user_id, username, token_name, channel_id, model, prompt_tokens, completion_tokens, quota, created_time, ip, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		log.UserID, log.Username, log.TokenName, log.ChannelID, log.Model, log.PromptTokens, log.CompletionTokens, log.Quota, log.CreatedTime, log.IP, log.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// LogFilter 日志查询筛选条件
type LogFilter struct {
	UserID    int64
	Model     string
	Status    int
	StartTime time.Time
	EndTime   time.Time
}

// ListLogs 分页查询日志
func ListLogs(filter LogFilter, page, pageSize int) ([]models.Log, int, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.UserID > 0 {
		where = append(where, "user_id = ?")
		args = append(args, filter.UserID)
	}
	if filter.Model != "" {
		where = append(where, "model = ?")
		args = append(args, filter.Model)
	}
	if filter.Status > 0 {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if !filter.StartTime.IsZero() {
		where = append(where, "created_time >= ?")
		args = append(args, filter.StartTime)
	}
	if !filter.EndTime.IsZero() {
		where = append(where, "created_time <= ?")
		args = append(args, filter.EndTime)
	}

	whereSQL := strings.Join(where, " AND ")

	// 查询总数
	var total int
	countSQL := fmt.Sprintf("SELECT COUNT(*) FROM logs WHERE %s", whereSQL)
	err := database.DB.QueryRow(countSQL, args...).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	// 查询列表
	offset := (page - 1) * pageSize
	if offset < 0 {
		offset = 0
	}
	listSQL := fmt.Sprintf("SELECT id, user_id, username, token_name, channel_id, model, prompt_tokens, completion_tokens, quota, created_time, ip, status FROM logs WHERE %s ORDER BY created_time DESC LIMIT ? OFFSET ?", whereSQL)
	args = append(args, pageSize, offset)

	rows, err := database.DB.Query(listSQL, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	logs := []models.Log{}
	for rows.Next() {
		var log models.Log
		err := rows.Scan(
			&log.ID,
			&log.UserID,
			&log.Username,
			&log.TokenName,
			&log.ChannelID,
			&log.Model,
			&log.PromptTokens,
			&log.CompletionTokens,
			&log.Quota,
			&log.CreatedTime,
			&log.IP,
			&log.Status,
		)
		if err != nil {
			return nil, 0, err
		}
		logs = append(logs, log)
	}

	return logs, total, nil
}

// GetLogStats 获取日志统计信息
func GetLogStats(filter LogFilter) (map[string]interface{}, error) {
	where := []string{"1=1"}
	args := []interface{}{}

	if filter.UserID > 0 {
		where = append(where, "user_id = ?")
		args = append(args, filter.UserID)
	}
	if filter.Model != "" {
		where = append(where, "model = ?")
		args = append(args, filter.Model)
	}
	if !filter.StartTime.IsZero() {
		where = append(where, "created_time >= ?")
		args = append(args, filter.StartTime)
	}
	if !filter.EndTime.IsZero() {
		where = append(where, "created_time <= ?")
		args = append(args, filter.EndTime)
	}

	whereSQL := strings.Join(where, " AND ")

	sql := fmt.Sprintf(`
		SELECT 
			COUNT(*) as total,
			SUM(CASE WHEN status=1 THEN 1 ELSE 0 END) as success,
			SUM(CASE WHEN status=2 THEN 1 ELSE 0 END) as failed,
			SUM(quota) as total_quota
		FROM logs 
		WHERE %s`, whereSQL)

	row := database.DB.QueryRow(sql, args...)

	var total, success, failed int
	var totalQuota interface{}
	err := row.Scan(&total, &success, &failed, &totalQuota)
	if err != nil {
		return nil, err
	}

	stats := map[string]interface{}{
		"total":       total,
		"success":     success,
		"failed":      failed,
		"total_quota": totalQuota,
	}

	if total > 0 {
		stats["error_rate"] = float64(failed) / float64(total) * 100
	} else {
		stats["error_rate"] = 0.0
	}

	return stats, nil
}