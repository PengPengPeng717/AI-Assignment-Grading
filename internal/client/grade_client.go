package client

import (
	"context"
	"fmt"

	"homework-correction-service/internal/limiter"
)

const (
	GradeAPIPath     = "/exam/api/grade"
	gradeDefaultQPS  = 30
	gradeQuestionDefaultType = "choice"
)

// GradeResponse 批改服务响应
type GradeResponse struct {
	RequestID     string  `json:"request_id"`
	IsCorrect     bool    `json:"is_correct"`
	Score         float64 `json:"score"`
	FullScore     float64 `json:"full_score"`
	Feedback      string  `json:"feedback"`
	ProcessTimeMs int     `json:"process_time_ms"`
}

// gradeRequest 批改服务请求体（与 API 文档字段一致）
type gradeRequest struct {
	QuestionID     string  `json:"question_id,omitempty"`
	QuestionText   string  `json:"question_text,omitempty"`
	QuestionType   string  `json:"question_type,omitempty"`
	UserAnswer     string  `json:"user_answer"`
	StandardAnswer string  `json:"standard_answer"`
	FullScore      float64 `json:"full_score,omitempty"`
}

// GradeClient 批改服务客户端，通过 HTTP 调用远端批改 API，并本地限流
type GradeClient struct {
	httpClient   *HTTPClient
	rateLimiter  *limiter.RateLimiter
}

// NewGradeClient 创建批改客户端；QPS 固定为 30
func NewGradeClient(httpClient *HTTPClient) *GradeClient {
	return &GradeClient{
		httpClient:  httpClient,
		rateLimiter: limiter.New(gradeDefaultQPS),
	}
}

// Grade 对比用户答案与标准答案进行批改。
// questionType 为空时使用默认 "choice"；fullScore 为 0 时在请求体中省略，由服务端默认 1.0
func (g *GradeClient) Grade(ctx context.Context, userAnswer, standardAnswer, questionType string, fullScore float64) (*GradeResponse, error) {
	if userAnswer == "" {
		return nil, fmt.Errorf("user_answer is required")
	}
	if standardAnswer == "" {
		return nil, fmt.Errorf("standard_answer is required")
	}

	if err := g.rateLimiter.Acquire(ctx); err != nil {
		return nil, err
	}

	qt := questionType
	if qt == "" {
		qt = gradeQuestionDefaultType
	}

	reqBody := gradeRequest{
		UserAnswer:     userAnswer,
		StandardAnswer: standardAnswer,
		QuestionType:   qt,
	}
	if fullScore != 0 {
		reqBody.FullScore = fullScore
	}

	var resp GradeResponse
	if err := g.httpClient.Post(ctx, GradeAPIPath, reqBody, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
