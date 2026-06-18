package repository

import (
	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"strings"
)

// GetChannelByID 获取渠道详情
func GetChannelByID(id int64) (*models.Channel, error) {
	ch := &models.Channel{}
	err := database.DB.QueryRow(
		"SELECT id, type, name, key, base_url, models, groups, used_quota, model_mapping, priority, weight, config, status, created_time FROM channels WHERE id = ?",
		id,
	).Scan(&ch.ID, &ch.Type, &ch.Name, &ch.Key, &ch.BaseURL, &ch.Models, &ch.Groups, &ch.UsedQuota, &ch.ModelMapping, &ch.Priority, &ch.Weight, &ch.Config, &ch.Status, &ch.CreatedTime)
	if err != nil {
		return nil, err
	}
	return ch, nil
}

// ListChannels 列出渠道，status=0表示所有状态
func ListChannels(status int) ([]models.Channel, error) {
	query := "SELECT id, type, name, key, base_url, models, groups, used_quota, model_mapping, priority, weight, config, status, created_time FROM channels"
	var args []interface{}
	if status != 0 {
		query += " WHERE status = ?"
		args = append(args, status)
	}
	query += " ORDER BY priority DESC, weight DESC"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []models.Channel
	for rows.Next() {
		ch := models.Channel{}
		if err := rows.Scan(&ch.ID, &ch.Type, &ch.Name, &ch.Key, &ch.BaseURL, &ch.Models, &ch.Groups, &ch.UsedQuota, &ch.ModelMapping, &ch.Priority, &ch.Weight, &ch.Config, &ch.Status, &ch.CreatedTime); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

// CreateChannel 创建渠道，返回插入ID
func CreateChannel(ch *models.Channel) (int64, error) {
	result, err := database.DB.Exec(
		"INSERT INTO channels (type, name, key, base_url, models, groups, used_quota, model_mapping, priority, weight, config, status) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)",
		ch.Type, ch.Name, ch.Key, ch.BaseURL, ch.Models, ch.Groups, ch.UsedQuota, ch.ModelMapping, ch.Priority, ch.Weight, ch.Config, ch.Status,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// UpdateChannel 更新渠道
func UpdateChannel(ch *models.Channel) error {
	_, err := database.DB.Exec(
		"UPDATE channels SET type=?, name=?, key=?, base_url=?, models=?, groups=?, used_quota=?, model_mapping=?, priority=?, weight=?, config=?, status=? WHERE id=?",
		ch.Type, ch.Name, ch.Key, ch.BaseURL, ch.Models, ch.Groups, ch.UsedQuota, ch.ModelMapping, ch.Priority, ch.Weight, ch.Config, ch.Status, ch.ID,
	)
	return err
}

// DeleteChannel 删除渠道
func DeleteChannel(id int64) error {
	_, err := database.DB.Exec("DELETE FROM channels WHERE id = ?", id)
	return err
}

// GetChannelIDsByModelAndGroup 从abilities表查找支持某模型的渠道ID列表
func GetChannelIDsByModelAndGroup(model, group string) ([]int64, error) {
	rows, err := database.DB.Query(
		"SELECT channel_id FROM abilities WHERE group_name = ? AND model = ?",
		group, model,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var ids []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// GetEnabledChannelsByIDs 根据ID列表获取启用的渠道
func GetEnabledChannelsByIDs(ids []int64) ([]models.Channel, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	placeholders := make([]string, len(ids))
	args := make([]interface{}, len(ids))
	for i, id := range ids {
		placeholders[i] = "?"
		args[i] = id
	}
	query := "SELECT id, type, name, key, base_url, models, groups, used_quota, model_mapping, priority, weight, config, status, created_time FROM channels WHERE id IN (" + strings.Join(placeholders, ",") + ") AND status = 1"

	rows, err := database.DB.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []models.Channel
	for rows.Next() {
		ch := models.Channel{}
		if err := rows.Scan(&ch.ID, &ch.Type, &ch.Name, &ch.Key, &ch.BaseURL, &ch.Models, &ch.Groups, &ch.UsedQuota, &ch.ModelMapping, &ch.Priority, &ch.Weight, &ch.Config, &ch.Status, &ch.CreatedTime); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

// UpdateChannelUsedQuota 更新渠道已用额度
func UpdateChannelUsedQuota(id, quota int64) error {
	_, err := database.DB.Exec(
		"UPDATE channels SET used_quota = used_quota + ? WHERE id = ?",
		quota, id,
	)
	return err
}