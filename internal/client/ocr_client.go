package client

import (
	"context"
	"encoding/json"

	"homework-correction-service/internal/limiter"
	"homework-correction-service/internal/models"
)

const ocrEndpoint = "/exam/api/ocr"

// OCRQPS OCR 服务端 QPS 上限
const OCRQPS = 15

// OCRClient 调用 OCR 服务识别图片区域文本
type OCRClient struct {
	httpClient   *HTTPClient
	rateLimiter  *limiter.RateLimiter
}

// NewOCRClient 创建 OCR 客户端（15 QPS 限流）
func NewOCRClient(httpClient *HTTPClient) *OCRClient {
	return &OCRClient{
		httpClient:  httpClient,
		rateLimiter: limiter.New(OCRQPS),
	}
}

// NewOCRClientWithLimiter 便于测试或注入自定义限流器
func NewOCRClientWithLimiter(httpClient *HTTPClient, rl *limiter.RateLimiter) *OCRClient {
	return &OCRClient{
		httpClient:  httpClient,
		rateLimiter: rl,
	}
}

// OCRResponse OCR HTTP 响应
type OCRResponse struct {
	RequestID     string    `json:"request_id"`
	Result        OCRResult `json:"result"`
	ProcessTimeMs int       `json:"process_time_ms"`
}

// OCRResult result 字段
type OCRResult struct {
	Text         string          `json:"text"`
	Confidence   float64         `json:"confidence"`
	CharBoxes    json.RawMessage `json:"char_boxes"`
}

type ocrRequestBody struct {
	ImageURL    string       `json:"image_url,omitempty"`
	ImageBase64 string       `json:"image_base64,omitempty"`
	BBox        *models.BBox `json:"bbox,omitempty"`
}

// Recognize 使用图片 URL 识别文本；bbox 为空则识别整图
func (c *OCRClient) Recognize(ctx context.Context, imageURL string, bbox *models.BBox) (*OCRResponse, error) {
	if err := c.rateLimiter.Acquire(ctx); err != nil {
		return nil, err
	}

	body := ocrRequestBody{
		ImageURL: imageURL,
		BBox:     bbox,
	}
	var resp OCRResponse
	if err := c.httpClient.Post(ctx, ocrEndpoint, body, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
