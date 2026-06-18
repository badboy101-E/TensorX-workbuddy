package relay

import (
	"bufio"
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// handleStreamResponse 处理 SSE 流式响应
func handleStreamResponse(c *gin.Context, rc *RelayContext, resp *http.Response) error {
	defer resp.Body.Close()

	// 1. 设置 SSE 响应头
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no") // nginx 不缓冲

	// 2. 创建 bufio.Scanner，增大缓冲区到 1MB
	scanner := bufio.NewScanner(resp.Body)
	scanner.Buffer(make([]byte, 0), 1024*1024)

	// 3. 逐行处理
	var responseText strings.Builder
	var usage *Usage

	for scanner.Scan() {
		line := scanner.Text()

		// 空行：写入空行保持SSE格式
		if line == "" {
			c.Writer.Write([]byte("\n"))
			c.Writer.Flush()
			continue
		}

		// data: [DONE] 标记结束
		if line == "data: [DONE]" {
			c.Writer.Write([]byte("data: [DONE]\n\n"))
			c.Writer.Flush()
			break
		}

		// data: 开头的 SSE 行
		if strings.HasPrefix(line, "data: ") {
			// 原样转发给客户端
			c.Writer.Write([]byte(line + "\n\n"))
			c.Writer.Flush()

			// 解析 chunk 提取信息
			data := strings.TrimPrefix(line, "data: ")
			var chunk ChatCompletionChunk
			json.Unmarshal([]byte(data), &chunk)

			// 累积 delta content
			for _, choice := range chunk.Choices {
				if choice.Delta != nil && choice.Delta.Content != "" {
					responseText.WriteString(choice.Delta.Content)
				}
			}

			// 提取 usage
			if chunk.Usage != nil {
				usage = chunk.Usage
			}
		} else {
			// 非 SSE 格式行（如注释行），原样转发
			c.Writer.Write([]byte(line + "\n"))
			c.Writer.Flush()
		}
	}

	// 4. 设置 rc 中的 token 统计
	if usage != nil {
		rc.PromptTokens = usage.PromptTokens
		rc.CompletionTokens = usage.CompletionTokens
	} else {
		// 估算
		rc.CompletionTokens = max(1, len(responseText.String())/4)
		rc.PromptTokens = 0 // 无法估算，在结算时使用默认值
	}

	return nil
}
