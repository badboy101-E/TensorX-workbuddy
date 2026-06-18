package billing

import (
	"api-gateway/internal/config"
	"api-gateway/internal/database"
	"fmt"
	"math"
)

// PreConsumeQuota 预扣额度，MVP固定预扣 ceil(2000 * modelRatio)
// 使用SQL原子操作确保并发安全
func PreConsumeQuota(userID, tokenID int64, model string) (int64, error) {
	ratio := getModelRatio(model)
	preConsumed := int64(math.Ceil(2000 * ratio))

	// 原子操作：扣除token额度，条件是无限额度或余额充足
	result, err := database.DB.Exec(
		"UPDATE tokens SET remain_quota = remain_quota - ? WHERE id = ? AND (unlimited_quota = 1 OR remain_quota >= ?)",
		preConsumed, tokenID, preConsumed,
	)
	if err != nil {
		return 0, fmt.Errorf("预扣额度失败: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("获取影响行数失败: %w", err)
	}
	if rowsAffected == 0 {
		return 0, fmt.Errorf("额度不足")
	}

	// 更新用户已用额度
	_, err = database.DB.Exec(
		"UPDATE users SET used_quota = used_quota + ? WHERE id = ?",
		preConsumed, userID,
	)
	if err != nil {
		return 0, fmt.Errorf("更新用户已用额度失败: %w", err)
	}

	return preConsumed, nil
}

// SettleQuota 结算额度，多退少补，返回实际消耗额度
func SettleQuota(userID, tokenID int64, model string, promptTokens, completionTokens int, preConsumed int64) int64 {
	ratio := getModelRatio(model)
	completionRatio := getCompletionRatio(model)

	// 实际额度 = promptTokens * ratio + completionTokens * ratio * completionRatio
	actualQuota := int64(math.Ceil(float64(promptTokens) * ratio + float64(completionTokens) * ratio * completionRatio))

	diff := actualQuota - preConsumed
	if diff != 0 {
		// 调整 token 额度
		if diff > 0 {
			// 实际消耗更多，继续扣除
			database.DB.Exec(
				"UPDATE tokens SET remain_quota = remain_quota - ? WHERE id = ? AND (unlimited_quota = 1 OR remain_quota >= ?)",
				diff, tokenID, diff,
			)
		} else {
			// 实际消耗更少，退还差额
			database.DB.Exec(
				"UPDATE tokens SET remain_quota = remain_quota + ? WHERE id = ?",
				-diff, tokenID,
			)
		}

		// 调整用户已用额度
		database.DB.Exec(
			"UPDATE users SET used_quota = used_quota + ? WHERE id = ?",
			diff, userID,
		)
	}

	return actualQuota
}

// RefundQuota 退还预扣额度
func RefundQuota(userID, tokenID int64, preConsumed int64) {
	// 退还 token 额度
	database.DB.Exec(
		"UPDATE tokens SET remain_quota = remain_quota + ? WHERE id = ?",
		preConsumed, tokenID,
	)

	// 退还用户已用额度
	database.DB.Exec(
		"UPDATE users SET used_quota = used_quota - ? WHERE id = ?",
		preConsumed, userID,
	)
}

// getModelRatio 获取模型倍率
func getModelRatio(model string) float64 {
	if ratio, ok := config.Cfg.ModelRatios[model]; ok {
		return ratio
	}
	return 1.0 // 默认倍率
}

// getCompletionRatio 获取补全倍率
func getCompletionRatio(model string) float64 {
	if ratio, ok := config.Cfg.CompletionRatios[model]; ok {
		return ratio
	}
	return 1.0 // 默认补全倍率
}