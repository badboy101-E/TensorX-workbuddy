package models

import (
	"database/sql"
	"time"
)

// User 用户模型
type User struct {
	ID          int64        `json:"id"`
	Username    string       `json:"username"`
	Password    string       `json:"-"` // 不返回密码
	Email       string       `json:"email"`
	Role        int          `json:"role"` // 0:普通用户 1:管理员 100:超级管理员
	Quota       int64        `json:"quota"`
	UsedQuota   int64        `json:"used_quota"`
	CreatedTime time.Time    `json:"created_time"`
	Status      int          `json:"status"` // 1:正常 2:禁用
}

// Token API Key 模型
type Token struct {
	ID           int64        `json:"id"`
	UserID       int64        `json:"user_id"`
	Key          string       `json:"key"`
	Name         string       `json:"name"`
	RemainQuota  int64        `json:"remain_quota"`
	UsedQuota    int64        `json:"used_quota"`
	Models       string       `json:"models"` // JSON 数组
	ExpiredTime  sql.NullTime `json:"expired_time"`
	Subnet       string       `json:"subnet"`
	UnlimitedQuota bool        `json:"unlimited_quota"`
	Status       int          `json:"status"`
	CreatedTime  time.Time    `json:"created_time"`
}

// Channel 渠道模型（后端代理池）
type Channel struct {
	ID            int64        `json:"id"`
	Type          int          `json:"type"` // 渠道类型
	Name          string       `json:"name"`
	Key           string       `json:"key"`
	BaseURL       string       `json:"base_url"`
	Models        string       `json:"models"` // JSON 数组
	Groups        string       `json:"groups"` // JSON 数组
	UsedQuota     int64        `json:"used_quota"`
	ModelMapping  string       `json:"model_mapping"` // JSON
	Priority      int          `json:"priority"`
	Weight        int          `json:"weight"`
	Config        string       `json:"config"` // JSON
	Status        int          `json:"status"` // 1:启用 2:禁用
	CreatedTime   time.Time    `json:"created_time"`
}

// Log 请求日志模型
type Log struct {
	ID              int64     `json:"id"`
	UserID          int64     `json:"user_id"`
	Username        string    `json:"username"`
	TokenName       string    `json:"token_name"`
	ChannelID       int64     `json:"channel_id"`
	Model           string    `json:"model"`
	PromptTokens    int       `json:"prompt_tokens"`
	CompletionTokens int      `json:"completion_tokens"`
	Quota           int64     `json:"quota"`
	CreatedTime     time.Time `json:"created_time"`
	IP              string    `json:"ip"`
	Status          int       `json:"status"` // 1:成功 2:失败
}

// Redemption 兑换码模型
type Redemption struct {
	ID         int64        `json:"id"`
	Key        string       `json:"key"`
	Quota      int64        `json:"quota"`
	Status     int          `json:"status"` // 1:未使用 2:已使用 3:已过期
	UsedTime   sql.NullTime `json:"used_time"`
	UsedBy     int64        `json:"used_by"`
	CreatedTime time.Time    `json:"created_time"`
}

// Option 系统配置模型
type Option struct {
	Key        string    `json:"key"`
	Value      string    `json:"value"`
	CreatedTime time.Time `json:"created_time"`
	UpdatedTime time.Time `json:"updated_time"`
}
