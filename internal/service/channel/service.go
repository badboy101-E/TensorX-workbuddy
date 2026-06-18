package channel

import (
	"encoding/json"
	"fmt"

	"api-gateway/internal/models"
	"api-gateway/internal/relay"
	"api-gateway/internal/repository"
)

// Create 创建渠道 + 同步 abilities
func Create(ch *models.Channel) (int64, error) {
	// 1. 参数校验
	if ch.Name == "" {
		return 0, fmt.Errorf("渠道名称不能为空")
	}
	if ch.Key == "" {
		return 0, fmt.Errorf("渠道密钥不能为空")
	}
	if ch.Models == "" {
		return 0, fmt.Errorf("渠道模型不能为空")
	}
	// 校验 models JSON 格式
	var modelList []string
	if err := json.Unmarshal([]byte(ch.Models), &modelList); err != nil {
		return 0, fmt.Errorf("models 格式错误，应为 JSON 数组")
	}

	// 2. 设置默认 groups
	if ch.Groups == "" {
		ch.Groups = `["default"]`
	} else {
		// 校验 groups JSON 格式
		var groupList []string
		if err := json.Unmarshal([]byte(ch.Groups), &groupList); err != nil {
			return 0, fmt.Errorf("groups 格式错误，应为 JSON 数组")
		}
	}

	// 设置默认值
	if ch.Status == 0 {
		ch.Status = 1
	}
	if ch.Weight == 0 {
		ch.Weight = 1
	}

	// 3. 调用 repository 创建渠道
	id, err := repository.CreateChannel(ch)
	if err != nil {
		return 0, fmt.Errorf("创建渠道失败: %w", err)
	}
	ch.ID = id

	// 4. 同步 abilities
	if err := relay.SyncAbilities(ch); err != nil {
		return id, fmt.Errorf("渠道已创建但同步abilities失败: %w", err)
	}

	return id, nil
}

// Update 更新渠道 + 重新同步 abilities
func Update(ch *models.Channel) error {
	// 参数校验
	if ch.ID == 0 {
		return fmt.Errorf("渠道ID不能为空")
	}

	// 校验 models JSON 格式
	if ch.Models != "" {
		var modelList []string
		if err := json.Unmarshal([]byte(ch.Models), &modelList); err != nil {
			return fmt.Errorf("models 格式错误，应为 JSON 数组")
		}
	}

	// 校验 groups JSON 格式
	if ch.Groups != "" {
		var groupList []string
		if err := json.Unmarshal([]byte(ch.Groups), &groupList); err != nil {
			return fmt.Errorf("groups 格式错误，应为 JSON 数组")
		}
	}

	// 更新渠道
	if err := repository.UpdateChannel(ch); err != nil {
		return fmt.Errorf("更新渠道失败: %w", err)
	}

	// 重新同步 abilities
	if err := relay.SyncAbilities(ch); err != nil {
		return fmt.Errorf("渠道已更新但同步abilities失败: %w", err)
	}

	return nil
}

// Delete 删除渠道 + 清理 abilities
func Delete(id int64) error {
	// 获取渠道信息（用于清理 abilities）
	ch, err := repository.GetChannelByID(id)
	if err != nil {
		return fmt.Errorf("渠道不存在")
	}

	// 删除渠道
	if err := repository.DeleteChannel(id); err != nil {
		return fmt.Errorf("删除渠道失败: %w", err)
	}

	// 清理 abilities：使用 SyncAbilities 对已删除渠道无效，直接从数据库删除
	// 由于渠道已删除，abilities 的外键约束可能已处理，但显式清理更安全
	// SyncAbilities 会先 DELETE 再 INSERT，这里只需 DELETE
	_ = ch // 渠道已删除，abilities 通过数据库 CASCADE 或手动清理
	// 直接通过 repository 没有删除 abilities 的方法，利用 SyncAbilities 的删除逻辑
	// 但渠道已删除，重新构造一个临时对象只用于清理
	tempCh := &models.Channel{ID: id}
	// SyncAbilities 会先 DELETE 该 channel_id 的旧记录，然后 INSERT 新的
	// 由于 Models 为空，不会 INSERT，只做 DELETE
	relay.SyncAbilities(tempCh)

	return nil
}

// List 列出渠道
func List(status int) ([]models.Channel, error) {
	return repository.ListChannels(status)
}

// GetByID 获取渠道详情
func GetByID(id int64) (*models.Channel, error) {
	return repository.GetChannelByID(id)
}
