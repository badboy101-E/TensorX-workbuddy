package relay

import (
	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"encoding/json"
	"fmt"
	"math/rand"
	"sort"
)

// SelectChannel 从abilities表查找渠道，按priority/weight排序后加权随机选择
func SelectChannel(model, group string, excludeIDs map[int64]bool) (*models.Channel, string, error) {
	// 从abilities表查找支持该模型的渠道ID
	rows, err := database.DB.Query(
		"SELECT channel_id FROM abilities WHERE group_name = ? AND model = ?",
		group, model,
	)
	if err != nil {
		return nil, "", fmt.Errorf("查询abilities失败: %w", err)
	}
	defer rows.Close()

	var channelIDs []int64
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			return nil, "", fmt.Errorf("扫描channel_id失败: %w", err)
		}
		channelIDs = append(channelIDs, id)
	}
	if err := rows.Err(); err != nil {
		return nil, "", fmt.Errorf("遍历abilities结果失败: %w", err)
	}

	if len(channelIDs) == 0 {
		return nil, "", fmt.Errorf("没有渠道支持模型 %s (分组: %s)", model, group)
	}

	// 获取渠道详情，过滤 status=1，排除 excludeIDs
	channels := make([]models.Channel, 0, len(channelIDs))
	for _, id := range channelIDs {
		if excludeIDs != nil && excludeIDs[id] {
			continue
		}
		ch := models.Channel{}
		err := database.DB.QueryRow(
			"SELECT id, type, name, key, base_url, models, groups, used_quota, model_mapping, priority, weight, config, status, created_time FROM channels WHERE id = ? AND status = 1",
			id,
		).Scan(&ch.ID, &ch.Type, &ch.Name, &ch.Key, &ch.BaseURL, &ch.Models, &ch.Groups, &ch.UsedQuota, &ch.ModelMapping, &ch.Priority, &ch.Weight, &ch.Config, &ch.Status, &ch.CreatedTime)
		if err != nil {
			continue // 渠道不存在或未启用，跳过
		}
		channels = append(channels, ch)
	}

	if len(channels) == 0 {
		return nil, "", fmt.Errorf("没有可用渠道支持模型 %s (分组: %s)", model, group)
	}

	// 按 priority 降序排序
	sort.Slice(channels, func(i, j int) bool {
		return channels[i].Priority > channels[j].Priority
	})

	// 找到最高 priority 的渠道组
	maxPriority := channels[0].Priority
	var topChannels []models.Channel
	for _, ch := range channels {
		if ch.Priority == maxPriority {
			topChannels = append(topChannels, ch)
		} else {
			break // 已按priority降序排列，后面的priority更低
		}
	}

	// 在同 priority 组内加权随机
	selected := weightedRandom(topChannels)

	// 应用模型映射
	mappedModel := applyModelMapping(selected, model)

	return selected, mappedModel, nil
}

// SyncAbilities 同步渠道能力到abilities表
func SyncAbilities(channel *models.Channel) error {
	// 先删除该渠道的旧abilities
	_, err := database.DB.Exec("DELETE FROM abilities WHERE channel_id = ?", channel.ID)
	if err != nil {
		return fmt.Errorf("删除旧abilities失败: %w", err)
	}

	// 解析 models 和 groups
	var modelList []string
	if err := json.Unmarshal([]byte(channel.Models), &modelList); err != nil {
		return fmt.Errorf("解析models JSON失败: %w", err)
	}

	var groupList []string
	if channel.Groups == "" {
		groupList = []string{"default"}
	} else {
		if err := json.Unmarshal([]byte(channel.Groups), &groupList); err != nil {
			return fmt.Errorf("解析groups JSON失败: %w", err)
		}
	}

	// 插入新的abilities
	for _, group := range groupList {
		for _, model := range modelList {
			_, err := database.DB.Exec(
				"INSERT INTO abilities (group_name, model, channel_id) VALUES (?, ?, ?)",
				group, model, channel.ID,
			)
			if err != nil {
				return fmt.Errorf("插入ability失败 (group=%s, model=%s): %w", group, model, err)
			}
		}
	}

	return nil
}

// applyModelMapping 应用模型映射
func applyModelMapping(channel *models.Channel, model string) string {
	if channel.ModelMapping == "" {
		return model
	}
	var mapping map[string]string
	if err := json.Unmarshal([]byte(channel.ModelMapping), &mapping); err != nil {
		return model // 映射解析失败，返回原始模型名
	}
	if mapped, ok := mapping[model]; ok {
		return mapped
	}
	return model
}

// weightedRandom 加权随机选择渠道
func weightedRandom(channels []models.Channel) *models.Channel {
	if len(channels) == 1 {
		return &channels[0]
	}

	totalWeight := 0
	for _, ch := range channels {
		totalWeight += ch.Weight
	}

	if totalWeight == 0 {
		return &channels[0] // 所有权重为0时选第一个
	}

	r := rand.Intn(totalWeight)
	for i, ch := range channels {
		r -= ch.Weight
		if r < 0 {
			return &channels[i]
		}
	}

	return &channels[len(channels)-1]
}