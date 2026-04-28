package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"homework-correction-service/pkg/utils"
)

// HTTPClient 带重试和超时的HTTP客户端
type HTTPClient struct {
	client     *http.Client
	baseURL    string
	maxRetries int
	timeout    time.Duration
}

// NewHTTPClient 创建HTTP客户端
func NewHTTPClient(baseURL string, timeoutSec int, maxRetries int) *HTTPClient {
	return &HTTPClient{
		client: &http.Client{
			Timeout: time.Duration(timeoutSec) * time.Second,
		},
		baseURL:    baseURL,
		maxRetries: maxRetries,
		timeout:    time.Duration(timeoutSec) * time.Second,
	}
}

// Post 发送POST请求（带重试）
func (c *HTTPClient) Post(ctx context.Context, path string, requestBody interface{}, responseBody interface{}) error {
	url := c.baseURL + path

	retryFunc := func() error {
		// 创建请求
		bodyBytes, err := json.Marshal(requestBody)
		if err != nil {
			return fmt.Errorf("failed to marshal request: %w", err)
		}

		req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(bodyBytes))
		if err != nil {
			return fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("Content-Type", "application/json")

		// 发送请求
		resp, err := c.client.Do(req)
		if err != nil {
			return fmt.Errorf("request failed: %w", err)
		}
		defer resp.Body.Close()

		// 读取响应
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return fmt.Errorf("failed to read response: %w", err)
		}

		// 检查状态码
		if resp.StatusCode == http.StatusTooManyRequests {
			return fmt.Errorf("rate limited (429)")
		}

		if resp.StatusCode >= 500 {
			return fmt.Errorf("server error (%d): %s", resp.StatusCode, string(body))
		}

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("unexpected status (%d): %s", resp.StatusCode, string(body))
		}

		// 解析响应
		if responseBody != nil {
			if err := json.Unmarshal(body, responseBody); err != nil {
				return fmt.Errorf("failed to unmarshal response: %w", err)
			}
		}

		return nil
	}

	// 使用指数退避重试
	baseDelay := time.Second
	return utils.RetryWithBackoff(ctx, c.maxRetries, baseDelay, retryFunc)
}
