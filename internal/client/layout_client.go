package client

import (
	"context"
	"fmt"

	"homework-correction-service/internal/limiter"
)

const layoutAPIPath = "/exam/api/layout"

const layoutDefaultQPS = 10

// BBox 归一化或像素坐标下的矩形框（由服务端约定）
type BBox struct {
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
	X2 float64 `json:"x2"`
	Y2 float64 `json:"y2"`
}

// LayoutRegion 题目或作答区域
type LayoutRegion struct {
	RegionID     string  `json:"region_id"`
	RegionType   string  `json:"region_type"`
	BBox         BBox    `json:"bbox"`
	Confidence   float64 `json:"confidence"`
	QuestionType string  `json:"question_type"`
}

// LayoutResponse Layout 服务响应
type LayoutResponse struct {
	RequestID     string         `json:"request_id"`
	ImageWidth    int            `json:"image_width"`
	ImageHeight   int            `json:"image_height"`
	Subject       string         `json:"subject"`
	QuestionType  string         `json:"question_type"`
	Regions       []LayoutRegion `json:"regions"`
	ProcessTimeMS int            `json:"process_time_ms"`
}

// LayoutClient 调用 Layout 服务，检测题目与作答区域
type LayoutClient struct {
	httpClient   *HTTPClient
	rateLimiter  *limiter.RateLimiter
}

// NewLayoutClient 创建 Layout 客户端（QPS=10）
func NewLayoutClient(httpClient *HTTPClient) *LayoutClient {
	return &LayoutClient{
		httpClient:  httpClient,
		rateLimiter: limiter.New(layoutDefaultQPS),
	}
}

// DetectRegions 通过图片 URL 调用 Layout 接口，返回检测到的区域
func (c *LayoutClient) DetectRegions(ctx context.Context, imageURL string) (*LayoutResponse, error) {
	if c == nil || c.httpClient == nil {
		return nil, fmt.Errorf("layout client: http client is nil")
	}
	if c.rateLimiter == nil {
		return nil, fmt.Errorf("layout client: rate limiter is nil")
	}
	if imageURL == "" {
		return nil, fmt.Errorf("layout client: image_url is required")
	}

	if err := c.rateLimiter.Acquire(ctx); err != nil {
		return nil, err
	}

	body := map[string]string{"image_url": imageURL}
	var out LayoutResponse
	if err := c.httpClient.Post(ctx, layoutAPIPath, body, &out); err != nil {
		return nil, err
	}
	return &out, nil
}
