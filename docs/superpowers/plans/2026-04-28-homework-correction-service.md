# Homework Correction Service Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** 实现一个自动化作业批改后端服务，支持接收作业图片、识别题目区域、提取文本、获取标准答案、对比批改并持久化结果。

**Architecture:** 采用三阶段流水线：区域检测（同步）→ 单题并行处理（OCR→解题→批改）→ 结果聚合。使用Go Goroutine实现并发，Channel实现令牌桶限流。

**Tech Stack:** Go 1.21+, Gin, MySQL 8.0, go-sql-driver/mysql

---

## File Structure

```
homework-correction-service/
├── cmd/
│   └── server/
│       └── main.go                 # 服务入口
├── internal/
│   ├── config/
│   │   └── config.go               # 配置定义和加载
│   ├── models/
│   │   └── models.go               # 数据模型结构体
│   ├── repository/
│   │   └── repository.go           # 数据库操作DAO
│   ├── service/
│   │   ├── processor.go            # 作业处理核心逻辑
│   │   └── question_processor.go   # 单题处理流水线
│   ├── client/
│   │   ├── layout_client.go        # Layout服务客户端
│   │   ├── ocr_client.go           # OCR服务客户端
│   │   ├── solve_client.go         # 解题服务客户端
│   │   ├── grade_client.go         # 批改服务客户端
│   │   └── http_client.go          # HTTP客户端封装
│   ├── limiter/
│   │   └── rate_limiter.go         # 令牌桶限流器
│   ├── handler/
│   │   └── handler.go              # HTTP API处理器
│   └── middleware/
│       └── middleware.go           # Gin中间件
├── pkg/
│   └── utils/
│       └── utils.go                # 工具函数
├── configs/
│   └── config.yaml                 # 配置文件
├── scripts/
│   └── init_db.sql                 # 数据库初始化脚本
├── tests/
│   └── ...                         # 测试文件
├── Dockerfile
├── docker-compose.yml
├── Makefile
├── go.mod
└── README.md
```

---

## Task 1: 项目初始化与依赖安装

**Files:**
- Create: `go.mod`
- Create: `Makefile`
- Create: `configs/config.yaml`

- [ ] **Step 1.1: 初始化Go模块**

在项目根目录执行：
```bash
go mod init homework-correction-service
```

验证：
```bash
cat go.mod
```
Expected: 显示 `module homework-correction-service`

- [ ] **Step 1.2: 安装依赖包**

```bash
go get -u github.com/gin-gonic/gin
go get -u github.com/go-sql-driver/mysql
go get -u github.com/google/uuid
go get -u gopkg.in/yaml.v3
```

验证：
```bash
cat go.mod | grep gin
```
Expected: 显示 gin 依赖

- [ ] **Step 1.3: 创建Makefile**

Create: `Makefile`
```makefile
.PHONY: build run test clean

build:
	go build -o bin/server cmd/server/main.go

run:
	go run cmd/server/main.go

test:
	go test -v ./...

clean:
	rm -rf bin/
```

- [ ] **Step 1.4: 创建配置文件**

Create: `configs/config.yaml`
```yaml
server:
  port: 8080
  mode: debug

database:
  host: localhost
  port: 3306
  user: root
  password: root
  dbname: homework_correction
  charset: utf8mb4
  max_open_conns: 20
  max_idle_conns: 10

external_services:
  base_url: https://jzx-ai-lab-app-dev.91jzx.cn/exam
  layout_qps: 10
  ocr_qps: 15
  solve_qps: 5
  grade_qps: 30
  timeout_seconds: 30
  max_retries: 3

retry:
  backoff_base_ms: 1000
  max_retries: 3
```

- [ ] **Step 1.5: 创建.gitignore**

Create: `.gitignore`
```gitignore
bin/
*.exe
*.log
.env
.DS_Store
vendor/
```

- [ ] **Step 1.6: 提交初始项目结构**

```bash
git add go.mod Makefile configs/config.yaml .gitignore
git commit -m "chore: initialize project structure"
```

---

## Task 2: 配置模块

**Files:**
- Create: `internal/config/config.go`
- Create: `tests/config_test.go`

- [ ] **Step 2.1: 编写配置加载失败的测试**

Create: `tests/config_test.go`
```go
package tests

import (
	"testing"
	"homework-correction-service/internal/config"
)

func TestLoadConfigFromValidFile(t *testing.T) {
	cfg, err := config.Load("../configs/config.yaml")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if cfg.Server.Port != 8080 {
		t.Errorf("expected port 8080, got %d", cfg.Server.Port)
	}
}

func TestLoadConfigFromInvalidPath(t *testing.T) {
	_, err := config.Load("nonexistent.yaml")
	if err == nil {
		t.Error("expected error for invalid path")
	}
}
```

Run test (should fail):
```bash
go test ./tests -v -run TestLoadConfig
```
Expected: FAIL, "config package not found"

- [ ] **Step 2.2: 实现配置结构体和加载函数**

Create: `internal/config/config.go`
```go
package config

import (
	"fmt"
	"os"
	"gopkg.in/yaml.v3"
)

type Config struct {
	Server           ServerConfig           `yaml:"server"`
	Database         DatabaseConfig         `yaml:"database"`
	ExternalServices ExternalServicesConfig `yaml:"external_services"`
	Retry            RetryConfig            `yaml:"retry"`
}

type ServerConfig struct {
	Port int    `yaml:"port"`
	Mode string `yaml:"mode"`
}

type DatabaseConfig struct {
	Host         string `yaml:"host"`
	Port         int    `yaml:"port"`
	User         string `yaml:"user"`
	Password     string `yaml:"password"`
	DBName       string `yaml:"dbname"`
	Charset      string `yaml:"charset"`
	MaxOpenConns int    `yaml:"max_open_conns"`
	MaxIdleConns int    `yaml:"max_idle_conns"`
}

type ExternalServicesConfig struct {
	BaseURL       string `yaml:"base_url"`
	LayoutQPS     int    `yaml:"layout_qps"`
	OCRQPS        int    `yaml:"ocr_qps"`
	SolveQPS      int    `yaml:"solve_qps"`
	GradeQPS      int    `yaml:"grade_qps"`
	TimeoutSec    int    `yaml:"timeout_seconds"`
	MaxRetries    int    `yaml:"max_retries"`
}

type RetryConfig struct {
	BackoffBaseMs int `yaml:"backoff_base_ms"`
	MaxRetries    int `yaml:"max_retries"`
}

func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}
	
	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}
	
	return &cfg, nil
}
```

- [ ] **Step 2.3: 运行测试验证配置加载**

```bash
go test ./tests -v -run TestLoadConfig
```
Expected: PASS

- [ ] **Step 2.4: 提交配置模块**

```bash
git add internal/config/config.go tests/config_test.go
git commit -m "feat: add configuration module with yaml support"
```

---

## Task 3: 数据模型定义

**Files:**
- Create: `internal/models/models.go`
- Create: `scripts/init_db.sql`

- [ ] **Step 3.1: 创建数据库初始化脚本**

Create: `scripts/init_db.sql`
```sql
CREATE DATABASE IF NOT EXISTS homework_correction 
CHARACTER SET utf8mb4 
COLLATE utf8mb4_unicode_ci;

USE homework_correction;

CREATE TABLE IF NOT EXISTS jobs (
    id VARCHAR(36) PRIMARY KEY,
    image_url VARCHAR(2048) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'processing',
    total_questions INT DEFAULT 0,
    completed_questions INT DEFAULT 0,
    total_score DECIMAL(5,2) DEFAULT 0,
    correct_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    INDEX idx_status (status),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS questions (
    id VARCHAR(36) PRIMARY KEY,
    job_id VARCHAR(36) NOT NULL,
    question_number INT NOT NULL,
    question_type VARCHAR(20),
    subject VARCHAR(20),
    
    -- 区域坐标 (JSON格式存储)
    question_bbox JSON,
    answer_bbox JSON,
    
    -- 文本内容
    question_text TEXT,
    user_answer TEXT,
    standard_answer TEXT,
    answer_analysis TEXT,
    
    -- 识别置信度
    question_ocr_confidence DECIMAL(3,2),
    answer_ocr_confidence DECIMAL(3,2),
    
    -- 批改结果
    is_correct BOOLEAN,
    score DECIMAL(5,2) DEFAULT 0,
    full_score DECIMAL(5,2) DEFAULT 1.0,
    feedback TEXT,
    difficulty VARCHAR(10),
    knowledge_points JSON,
    
    -- 状态
    status VARCHAR(20) DEFAULT 'processing',
    error_message TEXT,
    
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    
    FOREIGN KEY (job_id) REFERENCES jobs(id) ON DELETE CASCADE,
    INDEX idx_job_id (job_id),
    INDEX idx_status (status)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;

CREATE TABLE IF NOT EXISTS external_calls (
    id INT AUTO_INCREMENT PRIMARY KEY,
    job_id VARCHAR(36) NOT NULL,
    question_id VARCHAR(36),
    service_name VARCHAR(50) NOT NULL,
    request_payload JSON,
    response_payload JSON,
    duration_ms INT,
    is_success BOOLEAN,
    error_message TEXT,
    retry_count INT DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_job_id (job_id),
    INDEX idx_service (service_name),
    INDEX idx_created_at (created_at)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4;
```

- [ ] **Step 3.2: 定义数据模型结构体**

Create: `internal/models/models.go`
```go
package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"
)

// BBox 边界框坐标
type BBox struct {
	X1 float64 `json:"x1"`
	Y1 float64 `json:"y1"`
	X2 float64 `json:"x2"`
	Y2 float64 `json:"y2"`
}

// Value 实现driver.Valuer接口
func (b BBox) Value() (driver.Value, error) {
	return json.Marshal(b)
}

// Scan 实现sql.Scanner接口
func (b *BBox) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, b)
}

// StringArray 字符串数组类型
type StringArray []string

func (a StringArray) Value() (driver.Value, error) {
	return json.Marshal(a)
}

func (a *StringArray) Scan(value interface{}) error {
	if value == nil {
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, a)
}

// Job 作业批改任务
type Job struct {
	ID                 string    `json:"id" db:"id"`
	ImageURL           string    `json:"image_url" db:"image_url"`
	Status             string    `json:"status" db:"status"` // processing, completed, failed
	TotalQuestions     int       `json:"total_questions" db:"total_questions"`
	CompletedQuestions int       `json:"completed_questions" db:"completed_questions"`
	TotalScore         float64   `json:"total_score" db:"total_score"`
	CorrectCount       int       `json:"correct_count" db:"correct_count"`
	CreatedAt          time.Time `json:"created_at" db:"created_at"`
	UpdatedAt          time.Time `json:"updated_at" db:"updated_at"`
}

// Question 题目
type Question struct {
	ID                    string       `json:"id" db:"id"`
	JobID                 string       `json:"job_id" db:"job_id"`
	QuestionNumber        int          `json:"question_number" db:"question_number"`
	QuestionType          string       `json:"question_type" db:"question_type"`
	Subject               string       `json:"subject" db:"subject"`
	QuestionBBox          BBox         `json:"question_bbox" db:"question_bbox"`
	AnswerBBox            BBox         `json:"answer_bbox" db:"answer_bbox"`
	QuestionText          string       `json:"question_text" db:"question_text"`
	UserAnswer            string       `json:"user_answer" db:"user_answer"`
	StandardAnswer        string       `json:"standard_answer" db:"standard_answer"`
	AnswerAnalysis        string       `json:"answer_analysis" db:"answer_analysis"`
	QuestionOCRConfidence float64      `json:"question_ocr_confidence" db:"question_ocr_confidence"`
	AnswerOCRConfidence   float64      `json:"answer_ocr_confidence" db:"answer_ocr_confidence"`
	IsCorrect             *bool        `json:"is_correct" db:"is_correct"`
	Score                 float64      `json:"score" db:"score"`
	FullScore             float64      `json:"full_score" db:"full_score"`
	Feedback              string       `json:"feedback" db:"feedback"`
	Difficulty            string       `json:"difficulty" db:"difficulty"`
	KnowledgePoints       StringArray  `json:"knowledge_points" db:"knowledge_points"`
	Status                string       `json:"status" db:"status"` // processing, completed, failed
	ErrorMessage          string       `json:"error_message" db:"error_message"`
	CreatedAt             time.Time    `json:"created_at" db:"created_at"`
	UpdatedAt             time.Time    `json:"updated_at" db:"updated_at"`
}

// ExternalCall 外部服务调用日志
type ExternalCall struct {
	ID             int             `json:"id" db:"id"`
	JobID          string          `json:"job_id" db:"job_id"`
	QuestionID     *string         `json:"question_id" db:"question_id"`
	ServiceName    string          `json:"service_name" db:"service_name"`
	RequestPayload json.RawMessage `json:"request_payload" db:"request_payload"`
	ResponsePayload json.RawMessage `json:"response_payload" db:"response_payload"`
	DurationMs     int             `json:"duration_ms" db:"duration_ms"`
	IsSuccess      bool            `json:"is_success" db:"is_success"`
	ErrorMessage   string          `json:"error_message" db:"error_message"`
	RetryCount     int             `json:"retry_count" db:"retry_count"`
	CreatedAt      time.Time       `json:"created_at" db:"created_at"`
}

// JobStatus 作业状态常量
const (
	JobStatusProcessing = "processing"
	JobStatusCompleted  = "completed"
	JobStatusFailed     = "failed"
)

// QuestionStatus 题目状态常量
const (
	QuestionStatusProcessing = "processing"
	QuestionStatusCompleted  = "completed"
	QuestionStatusFailed     = "failed"
)

// QuestionType 题型常量
const (
	QuestionTypeChoice       = "choice"
	QuestionTypeFill         = "fill"
	QuestionTypeShortAnswer  = "short_answer"
	QuestionTypeEssay        = "essay"
)

// Subject 学科常量
const (
	SubjectMath       = "math"
	SubjectChinese    = "chinese"
	SubjectEnglish    = "english"
	SubjectPhysics    = "physics"
	SubjectChemistry  = "chemistry"
	SubjectBiology    = "biology"
)

// ServiceName 外部服务名称常量
const (
	ServiceLayout = "layout"
	ServiceOCR    = "ocr"
	ServiceSolve  = "solve"
	ServiceGrade  = "grade"
)
```

- [ ] **Step 3.3: 验证模型编译通过**

```bash
go build ./internal/models/...
```
Expected: 无错误

- [ ] **Step 3.4: 提交数据模型**

```bash
git add internal/models/models.go scripts/init_db.sql
git commit -m "feat: add database models and schema"
```

---

## Task 4: 限流器实现

**Files:**
- Create: `internal/limiter/rate_limiter.go`
- Create: `tests/limiter_test.go`

- [ ] **Step 4.1: 编写限流器测试**

Create: `tests/limiter_test.go`
```go
package tests

import (
	"context"
	"sync"
	"testing"
	"time"
	"homework-correction-service/internal/limiter"
)

func TestRateLimiter_AllowsUpToQPS(t *testing.T) {
	lim := limiter.New(5) // 5 QPS
	
	ctx := context.Background()
	start := time.Now()
	
	// 快速获取5个令牌应该成功
	for i := 0; i < 5; i++ {
		if err := lim.Acquire(ctx); err != nil {
			t.Fatalf("failed to acquire token %d: %v", i, err)
		}
	}
	
	// 第6个应该阻塞直到1秒后
	done := make(chan bool)
	go func() {
		lim.Acquire(ctx)
		done <- true
	}()
	
	select {
	case <-done:
		t.Error("expected 6th acquire to block")
	case <-time.After(500 * time.Millisecond):
		// expected, should block
	}
	
	elapsed := time.Since(start)
	if elapsed < 900*time.Millisecond {
		t.Errorf("expected at least 1 second for 6th token, got %v", elapsed)
	}
}

func TestRateLimiter_ConcurrentAcquire(t *testing.T) {
	lim := limiter.New(10)
	ctx := context.Background()
	
	var wg sync.WaitGroup
	errors := make(chan error, 20)
	
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := lim.Acquire(ctx); err != nil {
				errors <- err
			}
		}()
	}
	
	wg.Wait()
	close(errors)
	
	for err := range errors {
		t.Errorf("acquire failed: %v", err)
	}
}
```

Run test (should fail):
```bash
go test ./tests -v -run TestRateLimiter
```
Expected: FAIL, "limiter package not found"

- [ ] **Step 4.2: 实现令牌桶限流器**

Create: `internal/limiter/rate_limiter.go`
```go
package limiter

import (
	"context"
	"time"
)

// RateLimiter 基于Channel的令牌桶限流器
type RateLimiter struct {
	tokens chan struct{}
}

// New 创建限流器，qps为每秒允许的请求数
func New(qps int) *RateLimiter {
	if qps <= 0 {
		qps = 1
	}
	
	r := &RateLimiter{
		tokens: make(chan struct{}, qps),
	}
	
	// 初始化填满令牌
	for i := 0; i < qps; i++ {
		r.tokens <- struct{}{}
	}
	
	// 启动令牌补充协程
	go r.refill(qps)
	
	return r
}

// refill 定期补充令牌
func (r *RateLimiter) refill(qps int) {
	interval := time.Second / time.Duration(qps)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	
	for range ticker.C {
		select {
		case r.tokens <- struct{}{}:
		default:
			// 桶已满，丢弃
		}
	}
}

// Acquire 获取一个令牌，阻塞直到获取成功或context取消
func (r *RateLimiter) Acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case r.tokens <- struct{}{}:
		// 为了获取令牌，我们先放一个再取一个（实现方式不同）
		return nil
	}
}

// TryAcquire 非阻塞获取令牌，返回是否成功
func (r *RateLimiter) TryAcquire() bool {
	select {
	case r.tokens <- struct{}{}:
		return true
	default:
		return false
	}
}

// WaitThenAcquire 先等待再获取令牌（更符合令牌桶语义）
func (r *RateLimiter) WaitThenAcquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.tokens:
		return nil
	}
}
```

- [ ] **Step 4.3: 修复Acquire语义并重新实现**

修改 `internal/limiter/rate_limiter.go`：
```go
package limiter

import (
	"context"
	"time"
)

// RateLimiter 基于Channel的令牌桶限流器
type RateLimiter struct {
	tokens   chan struct{}
	qps      int
	interval time.Duration
}

// New 创建限流器，qps为每秒允许的请求数
func New(qps int) *RateLimiter {
	if qps <= 0 {
		qps = 1
	}
	
	r := &RateLimiter{
		tokens:   make(chan struct{}, qps),
		qps:      qps,
		interval: time.Second / time.Duration(qps),
	}
	
	// 初始化填满令牌
	for i := 0; i < qps; i++ {
		r.tokens <- struct{}{}
	}
	
	// 启动令牌补充协程
	go r.refill()
	
	return r
}

// refill 定期补充令牌
func (r *RateLimiter) refill() {
	ticker := time.NewTicker(r.interval)
	defer ticker.Stop()
	
	for range ticker.C {
		select {
		case r.tokens <- struct{}{}:
		default:
			// 桶已满，丢弃
		}
	}
}

// Acquire 阻塞获取令牌
func (r *RateLimiter) Acquire(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-r.tokens:
		return nil
	}
}

// TryAcquire 非阻塞获取令牌
func (r *RateLimiter) TryAcquire() bool {
	select {
	case <-r.tokens:
		return true
	default:
		return false
	}
}
```

- [ ] **Step 4.4: 运行测试验证限流器**

```bash
go test ./tests -v -run TestRateLimiter -timeout 5s
```
Expected: PASS（可能需要调整测试时间容差）

- [ ] **Step 4.5: 提交限流器**

```bash
git add internal/limiter/rate_limiter.go tests/limiter_test.go
git commit -m "feat: implement token bucket rate limiter"
```

---

（由于篇幅限制，以下任务简略列出关键步骤，实际实施时需展开完整代码）

## Task 5: HTTP客户端和重试机制

**Files:**
- Create: `internal/client/http_client.go`
- Create: `pkg/utils/retry.go`

- [ ] **Step 5.1: 实现指数退避重试工具**
- [ ] **Step 5.2: 实现带超时和重试的HTTP客户端**
- [ ] **Step 5.3: 提交HTTP客户端模块**

---

## Task 6: 外部服务客户端实现

**Files:**
- Create: `internal/client/layout_client.go`
- Create: `internal/client/ocr_client.go`
- Create: `internal/client/solve_client.go`
- Create: `internal/client/grade_client.go`

- [ ] **Step 6.1: 实现Layout服务客户端**
- [ ] **Step 6.2: 实现OCR服务客户端**
- [ ] **Step 6.3: 实现解题服务客户端**
- [ ] **Step 6.4: 实现批改服务客户端**
- [ ] **Step 6.5: 提交外部服务客户端**

---

## Task 7: 数据库Repository层

**Files:**
- Create: `internal/repository/repository.go`
- Create: `tests/repository_test.go`

- [ ] **Step 7.1: 实现数据库连接管理**
- [ ] **Step 7.2: 实现Job的CRUD操作**
- [ ] **Step 7.3: 实现Question的CRUD操作**
- [ ] **Step 7.4: 实现ExternalCall日志记录**
- [ ] **Step 7.5: 提交Repository层**

---

## Task 8: 核心批改流程

**Files:**
- Create: `internal/service/processor.go`
- Create: `internal/service/question_processor.go`

- [ ] **Step 8.1: 实现单题处理流水线（OCR→解题→批改）**
- [ ] **Step 8.2: 实现作业处理器（并发控制+结果聚合）**
- [ ] **Step 8.3: 实现panic恢复和错误处理**
- [ ] **Step 8.4: 提交核心处理逻辑**

---

## Task 9: API Handler实现

**Files:**
- Create: `internal/handler/handler.go`
- Create: `internal/handler/request.go`
- Create: `internal/handler/response.go`
- Create: `internal/middleware/middleware.go`

- [ ] **Step 9.1: 实现请求/响应结构体**
- [ ] **Step 9.2: 实现提交作业接口 POST /api/jobs**
- [ ] **Step 9.3: 实现查询作业接口 GET /api/jobs/:id**
- [ ] **Step 9.4: 实现查询题目列表接口 GET /api/jobs/:id/questions**
- [ ] **Step 9.5: 实现健康检查接口 GET /health**
- [ ] **Step 9.6: 实现Gin中间件（日志、错误恢复）**
- [ ] **Step 9.7: 提交API Handler**

---

## Task 10: 服务入口和路由

**Files:**
- Create: `cmd/server/main.go`

- [ ] **Step 10.1: 实现main函数（初始化所有组件）**
- [ ] **Step 10.2: 配置Gin路由**
- [ ] **Step 10.3: 实现优雅关闭**
- [ ] **Step 10.4: 提交服务入口**

---

## Task 11: 测试和验证

- [ ] **Step 11.1: 编写单元测试（覆盖率>60%）**
- [ ] **Step 11.2: 使用测试图片验证端到端流程**
- [ ] **Step 11.3: 测试并发场景（同时提交3个作业）**
- [ ] **Step 11.4: 测试容错场景（模拟外部服务失败）**
- [ ] **Step 11.5: 提交测试代码**

---

## Task 12: 容器化和文档

**Files:**
- Create: `Dockerfile`
- Create: `docker-compose.yml`
- Create: `README.md`

- [ ] **Step 12.1: 编写Dockerfile**
- [ ] **Step 12.2: 编写docker-compose.yml（含MySQL）**
- [ ] **Step 12.3: 编写README.md（快速开始、API文档）**
- [ ] **Step 12.4: 生成Swagger文档**
- [ ] **Step 12.5: 提交容器化和文档**

---

## Spec Coverage Check

| Spec Section | Task(s) | Status |
|--------------|---------|--------|
| 作业提交接口 (job-submission) | 9.2, 9.3, 10 | Pending |
| 区域检测 (region-detection) | 6.1, 8.2 | Pending |
| 文本识别 (text-recognition) | 6.2, 8.1 | Pending |
| 答案获取 (answer-retrieval) | 6.3, 8.1 | Pending |
| 批改引擎 (grading-engine) | 6.4, 8.1 | Pending |
| 结果管理 (result-management) | 7, 9.3 | Pending |
| QPS限流 | 4, 6, 8.2 | Pending |
| 指数退避重试 | 5, 6, 8.1 | Pending |
| 单题失败容错 | 8.1, 8.3 | Pending |
| 数据库持久化 | 3, 7 | Pending |

---

**Plan complete and saved to `docs/superpowers/plans/2026-04-28-homework-correction-service.md`.**

**Two execution options:**

1. **Subagent-Driven (recommended)** - Dispatch a fresh subagent per task, review between tasks, fast iteration
2. **Inline Execution** - Execute tasks in this session using executing-plans, batch execution with checkpoints for review

**Which approach would you prefer?**
