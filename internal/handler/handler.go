package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"time"

	"api-gateway/internal/billing"
	"api-gateway/internal/config"
	"api-gateway/internal/database"
	"api-gateway/internal/models"
	"api-gateway/internal/relay"
	"api-gateway/internal/repository"
	"api-gateway/internal/service/auth"
	"api-gateway/internal/service/channel"
	tokenSvc "api-gateway/internal/service/token"
	"api-gateway/internal/service/user"

	"github.com/gin-gonic/gin"
)

func Register(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
		Email    string `json:"email" binding:"required,email"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := user.Register(req.Username, req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "注册成功", "user": u})
}

func Login(c *gin.Context) {
	var req struct {
		Username string `json:"username" binding:"required"`
		Password string `json:"password" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	u, err := user.Login(req.Username, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "用户名或密码错误"})
		return
	}
	t, err := auth.GenerateJWT(u)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成Token失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"token": t, "user": u})
}

func GetCurrentUser(c *gin.Context) {
	uid := c.GetInt64("user_id")
	u, err := auth.GetUserByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u})
}

func ListTokens(c *gin.Context) {
	uid := c.GetInt64("user_id")
	list, err := tokenSvc.ListByUserID(uid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"tokens": list})
}

func CreateToken(c *gin.Context) {
	uid := c.GetInt64("user_id")
	var req struct {
		Name         string `json:"name"`
		RemainQuota int64  `json:"remain_quota"`
		Models       string `json:"models"`
		ExpiredDays int    `json:"expired_days"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	t, err := tokenSvc.Create(uid, req.Name, req.RemainQuota, req.Models, req.ExpiredDays)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "token": t})
}

func DeleteToken(c *gin.Context) {
	uid := c.GetInt64("user_id")
	tid := c.Param("id")
	err := tokenSvc.Delete(uid, tid)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

func ListUsers(c *gin.Context) {
	list, err := user.ListAll()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"users": list})
}

func GetUser(c *gin.Context) {
	uid := c.Param("id")
	u, err := user.GetByID(uid)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "用户不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"user": u})
}

func UpdateUser(c *gin.Context) {
	uid := c.Param("id")
	var req struct {
		Quota   *int64 `json:"quota"`
		Role    *int   `json:"role"`
		Status  *int   `json:"status"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := user.Update(uid, req.Quota, req.Role, req.Status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// ChatCompletions OpenAI 兼容转发接口
func ChatCompletions(c *gin.Context) {
	tokenID := c.GetInt64("token_id")
	userID := c.GetInt64("user_id")
	username := c.GetString("username")
	tokenName := c.GetString("token_name")

	// 1. 一次性读取请求体
	bodyBytes, err := io.ReadAll(c.Request.Body)
	if err != nil {
		c.JSON(http.StatusBadRequest, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "读取请求体失败", Type: "invalid_request_error"}})
		return
	}

	// 2. 解析请求，提取 model
	var req relay.ChatCompletionRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		c.JSON(http.StatusBadRequest, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "请求体格式错误", Type: "invalid_request_error"}})
		return
	}
	if req.Model == "" {
		c.JSON(http.StatusBadRequest, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "model 参数必填", Type: "invalid_request_error"}})
		return
	}

	// 3. 预扣额度
	preConsumed, err := billing.PreConsumeQuota(userID, tokenID, req.Model)
	if err != nil {
		c.JSON(http.StatusForbidden, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "额度不足", Type: "insufficient_quota"}})
		return
	}

	// 4. 选择渠道 + 重试循环
	maxRetry := config.Cfg.MaxRetry
	failedChannelIDs := make(map[int64]bool)
	var relayErr error

	for i := 0; i <= maxRetry; i++ {
		ch, mappedModel, selErr := relay.SelectChannel(req.Model, "default", failedChannelIDs)
		if selErr != nil {
			relayErr = selErr
			break
		}
		failedChannelIDs[ch.ID] = true

		rc := &relay.RelayContext{
			TokenID:          tokenID,
			UserID:           userID,
			Model:            req.Model,
			ChannelID:        ch.ID,
			IsStream:         req.Stream,
			MappedModel:      mappedModel,
			PreConsumedQuota: preConsumed,
		}

		relayErr = relay.RelayMain(c, rc, bodyBytes, ch)
		if relayErr == nil {
			// 成功：结算额度 + 更新渠道已用额度 + 记录日志
			actualQuota := billing.SettleQuota(userID, tokenID, req.Model, rc.PromptTokens, rc.CompletionTokens, preConsumed)
			repository.UpdateChannelUsedQuota(rc.ChannelID, actualQuota)
			repository.CreateLog(&models.Log{
				UserID:           userID,
				Username:         username,
				TokenName:        tokenName,
				ChannelID:        rc.ChannelID,
				Model:            req.Model,
				PromptTokens:     rc.PromptTokens,
				CompletionTokens: rc.CompletionTokens,
				Quota:            actualQuota,
				CreatedTime:      time.Now(),
				IP:               c.ClientIP(),
				Status:           1,
			})
			return
		}

		// 检查是否可重试
		if relayErr == relay.ErrBadRequest {
			break // 4xx 不重试
		}
		// 429/5xx 继续重试
	}

	// 失败：退还预扣 + 记录日志 + 返回错误
	billing.RefundQuota(userID, tokenID, preConsumed)
	repository.CreateLog(&models.Log{
		UserID:      userID,
		Username:    username,
		TokenName:   tokenName,
		Model:       req.Model,
		Quota:       0,
		CreatedTime: time.Now(),
		IP:          c.ClientIP(),
		Status:      2,
	})
	if !c.Writer.Written() {
		c.JSON(http.StatusServiceUnavailable, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "无可用渠道", Type: "server_error"}})
	}
}

// ListModels 返回可用模型列表
func ListModels(c *gin.Context) {
	rows, err := database.DB.Query("SELECT DISTINCT model FROM abilities WHERE group_name = 'default'")
	if err != nil {
		c.JSON(http.StatusInternalServerError, relay.ErrorResponse{Error: relay.ErrorDetail{Message: "查询模型列表失败", Type: "server_error"}})
		return
	}
	defer rows.Close()

	var modelList []relay.ModelInfo
	for rows.Next() {
		var m string
		if err := rows.Scan(&m); err != nil {
			continue
		}
		modelList = append(modelList, relay.ModelInfo{ID: m, Object: "model", Created: time.Now().Unix(), OwnedBy: "api-gateway"})
	}
	c.JSON(http.StatusOK, relay.ModelListResponse{Object: "list", Data: modelList})
}

// ListChannels 列出渠道
func ListChannels(c *gin.Context) {
	status := 0
	if s := c.Query("status"); s != "" {
		if v, err := strconv.Atoi(s); err == nil {
			status = v
		}
	}
	channels, err := channel.List(status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"channels": channels})
}

// CreateChannel 创建渠道
func CreateChannel(c *gin.Context) {
	var ch models.Channel
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := channel.Create(&ch)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "创建成功", "id": id})
}

// UpdateChannel 更新渠道
func UpdateChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的渠道ID"})
		return
	}
	var ch models.Channel
	if err := c.ShouldBindJSON(&ch); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	ch.ID = id
	if err := channel.Update(&ch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "更新成功"})
}

// DeleteChannel 删除渠道
func DeleteChannel(c *gin.Context) {
	idStr := c.Param("id")
	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "无效的渠道ID"})
		return
	}
	if err := channel.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "删除成功"})
}

// ListLogs 管理员查询所有日志
func ListLogs(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := repository.LogFilter{}
	if userIDStr := c.Query("user_id"); userIDStr != "" {
		if userID, err := strconv.ParseInt(userIDStr, 10, 64); err == nil {
			filter.UserID = userID
		}
	}
	if model := c.Query("model"); model != "" {
		filter.Model = model
	}
	if statusStr := c.Query("status"); statusStr != "" {
		if status, err := strconv.Atoi(statusStr); err == nil {
			filter.Status = status
		}
	}
	if startTimeStr := c.Query("start_time"); startTimeStr != "" {
		if startTime, err := time.Parse("2006-01-02 15:04:05", startTimeStr); err == nil {
			filter.StartTime = startTime
		}
	}
	if endTimeStr := c.Query("end_time"); endTimeStr != "" {
		if endTime, err := time.Parse("2006-01-02 15:04:05", endTimeStr); err == nil {
			filter.EndTime = endTime
		}
	}

	logs, total, err := repository.ListLogs(filter, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// ListMyLogs 用户查询自己的日志
func ListMyLogs(c *gin.Context) {
	userID := c.GetInt64("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	filter := repository.LogFilter{UserID: userID}
	logs, total, err := repository.ListLogs(filter, page, pageSize)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"logs":      logs,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	})
}

// GetStatsOverview 获取统计概览
func GetStatsOverview(c *gin.Context) {
	// 总用户数
	var totalUsers int
	database.DB.QueryRow("SELECT COUNT(*) FROM users").Scan(&totalUsers)

	// 总请求数
	var totalRequests int
	database.DB.QueryRow("SELECT COUNT(*) FROM logs").Scan(&totalRequests)

	// 总消费额度
	var totalQuota interface{}
	database.DB.QueryRow("SELECT SUM(quota) FROM logs WHERE status = 1").Scan(&totalQuota)

	// 今日请求数
	var todayRequests int
	database.DB.QueryRow("SELECT COUNT(*) FROM logs WHERE DATE(created_time) = DATE('now')").Scan(&todayRequests)

	// 错误率
	var errorRate float64
	var total, failed int
	database.DB.QueryRow("SELECT COUNT(*), SUM(CASE WHEN status=2 THEN 1 ELSE 0 END) FROM logs").Scan(&total, &failed)
	if total > 0 {
		errorRate = float64(failed) / float64(total) * 100
	}

	c.JSON(http.StatusOK, gin.H{
		"total_users":     totalUsers,
		"total_requests":   totalRequests,
		"total_quota":      totalQuota,
		"today_requests":   todayRequests,
		"error_rate":       errorRate,
	})
}

// GetStatsDaily 按日统计
func GetStatsDaily(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "7"))
	if days < 1 || days > 90 {
		days = 7
	}

	sql := `
		SELECT 
			DATE(created_time) as date,
			COUNT(*) as total,
			SUM(CASE WHEN status=1 THEN 1 ELSE 0 END) as success,
			SUM(quota) as cost
		FROM logs 
		WHERE created_time >= DATE('now', '-' || ? || ' days')
		GROUP BY DATE(created_time)
		ORDER BY date DESC
	`

	rows, err := database.DB.Query(sql, days)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer rows.Close()

	type DailyStat struct {
		Date    string `json:"date"`
		Total   int    `json:"total"`
		Success int    `json:"success"`
		Cost    int64  `json:"cost"`
	}

	stats := []DailyStat{}
	for rows.Next() {
		var stat DailyStat
		if err := rows.Scan(&stat.Date, &stat.Total, &stat.Success, &stat.Cost); err != nil {
			continue
		}
		stats = append(stats, stat)
	}

	c.JSON(http.StatusOK, gin.H{"daily": stats})
}
