package client

import (
	"context"
	"fmt"
	"strings"

	"homework-correction-service/internal/limiter"
)

const (
	solvePath              = "/exam/api/solve"
	defaultSolveSubject    = "math"
	defaultSolveQType      = "choice"
	solveClientDefaultQPS  = 5
)

// SolveResponse 解题服务响应
type SolveResponse struct {
	RequestID       string   `json:"request_id"`
	StandardAnswer  string   `json:"standard_answer"`
	AnswerAnalysis  string   `json:"answer_analysis"`
	Difficulty      string   `json:"difficulty"`
	KnowledgePoints []string `json:"knowledge_points"`
	ProcessTimeMs   int      `json:"process_time_ms"`
}

type solveRequestBody struct {
	QuestionText string `json:"question_text"`
	Subject      string `json:"subject"`
	QuestionType string `json:"question_type"`
}

// SolveClient 解题服务 HTTP 客户端（带 QPS 限流）
type SolveClient struct {
	httpClient    *HTTPClient
	rateLimiter   *limiter.RateLimiter
}

// NewSolveClient 创建解题客户端；限流为每秒最多 solveClientDefaultQPS 次请求
func NewSolveClient(httpClient *HTTPClient) *SolveClient {
	return &SolveClient{
		httpClient:  httpClient,
		rateLimiter: limiter.New(solveClientDefaultQPS),
	}
}

// Solve 根据题目文本请求标准答案（subject / questionType 为空时使用默认值 math / choice）
func (c *SolveClient) Solve(ctx context.Context, questionText, subject, questionType string) (*SolveResponse, error) {
	text := strings.TrimSpace(questionText)
	if text == "" {
		return nil, fmt.Errorf("question_text is required")
	}

	if err := c.rateLimiter.Acquire(ctx); err != nil {
		return nil, err
	}

	subj := strings.TrimSpace(subject)
	if subj == "" {
		subj = defaultSolveSubject
	}
	qtype := strings.TrimSpace(questionType)
	if qtype == "" {
		qtype = defaultSolveQType
	}

	req := solveRequestBody{
		QuestionText: text,
		Subject:      subj,
		QuestionType: qtype,
	}

	var resp SolveResponse
	if err := c.httpClient.Post(ctx, solvePath, req, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
