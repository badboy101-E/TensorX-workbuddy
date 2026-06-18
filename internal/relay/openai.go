package relay

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"api-gateway/internal/models"

	"github.com/gin-gonic/gin"
)

var (
	ErrRetry      = fmt.Errorf("retry with another channel")
	ErrBadRequest = fmt.Errorf("bad request from upstream")
)

// RelayMain 转发主逻辑
func RelayMain(c *gin.Context, rc *RelayContext, bodyBytes []byte, channel *models.Channel) error {
	// 1. 解析请求体
	var req ChatCompletionRequest
	if err := json.Unmarshal(bodyBytes, &req); err != nil {
		return ErrBadRequest
	}

	// 2. 替换 model 为 mappedModel
	req.Model = rc.MappedModel

	// 3. 流式请求注入 stream_options.include_usage = true
	if rc.IsStream {
		req.StreamOptions = &StreamOptions{IncludeUsage: true}
	}

	// 4. 重新序列化请求体
	modifiedBody, err := json.Marshal(req)
	if err != nil {
		return fmt.Errorf("序列化请求体失败: %w", err)
	}

	// 5. 构造目标 URL
	baseURL := strings.TrimRight(channel.BaseURL, "/")
	targetURL := baseURL + "/chat/completions"

	// 6. 构造 HTTP 请求
	httpReq, err := http.NewRequest(c.Request.Method, targetURL, strings.NewReader(string(modifiedBody)))
	if err != nil {
		return fmt.Errorf("构造请求失败: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")
	httpReq.Header.Set("Authorization", "Bearer "+channel.Key)

	// 7. 发送请求
	client := &http.Client{Timeout: 120 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return ErrRetry // 网络错误，触发重试
	}

	// 8. 检查响应状态码
	if resp.StatusCode == http.StatusOK {
		// 9. 根据 IsStream 分流
		if rc.IsStream {
			return handleStreamResponse(c, rc, resp)
		}
		return handleNonStreamResponse(c, rc, resp)
	}

	// 非200状态码，读取响应体后关闭
	resp.Body.Close()

	if resp.StatusCode == http.StatusTooManyRequests || resp.StatusCode >= 500 {
		return ErrRetry // 429/5xx 触发重试
	}

	if resp.StatusCode >= 400 {
		return ErrBadRequest // 4xx 不重试
	}

	return ErrRetry
}

// handleNonStreamResponse 处理非流式响应
func handleNonStreamResponse(c *gin.Context, rc *RelayContext, resp *http.Response) error {
	defer resp.Body.Close()

	// 1. 读取完整响应体
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("读取响应体失败: %w", err)
	}

	// 2. 解析为 ChatCompletionResponse 提取 usage
	var chatResp ChatCompletionResponse
	if err := json.Unmarshal(body, &chatResp); err == nil && chatResp.Usage != nil {
		rc.PromptTokens = chatResp.Usage.PromptTokens
		rc.CompletionTokens = chatResp.Usage.CompletionTokens
	}

	// 3. 复制响应头
	for key, values := range resp.Header {
		for _, value := range values {
			c.Writer.Header().Add(key, value)
		}
	}

	// 4. 原样写回客户端
	c.Data(resp.StatusCode, resp.Header.Get("Content-Type"), body)
	return nil
}
