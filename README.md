# Homework Correction Service

自动化作业批改后端服务，支持接收作业图片、识别题目区域、提取文本、获取标准答案、对比批改并持久化结果。

## 功能特性

- **作业提交**: 接收作业图片URL，创建异步批改任务
- **区域检测**: 自动识别图片中的题目区域和作答区域
- **文本识别**: OCR识别题目文本和学生答案
- **智能批改**: 获取标准答案并对比批改
- **结果查询**: 支持查询批改进度和详细结果
- **并发处理**: 利用Go协程并行处理多道题目
- **限流控制**: 严格控制外部服务QPS，避免超限
- **容错处理**: 单题失败不影响整体流程

## 技术栈

- **语言**: Go 1.21+
- **Web框架**: Gin
- **数据库**: MySQL 8.0
- **部署**: Docker + Docker Compose

## 快速开始

### 环境要求

- Go 1.21+
- MySQL 8.0
- Docker (可选)

### 本地运行

1. 克隆仓库
```bash
git clone <repository-url>
cd homework-correction-service
```

2. 安装依赖
```bash
go mod download
```

3. 配置数据库
- 创建MySQL数据库
- 执行 `scripts/init_db.sql` 初始化表结构

4. 修改配置
编辑 `configs/config.yaml`，配置数据库连接和外部服务地址

5. 运行服务
```bash
make run
```

### Docker部署

```bash
docker-compose up -d
```

服务将启动在 http://localhost:8080

## API文档

### 健康检查
```bash
GET /health
```

### 提交作业
```bash
POST /api/jobs
Content-Type: application/json

{
  "image_url": "http://example.com/exam_paper.jpg"
}
```

响应:
```json
{
  "job_id": "uuid-string"
}
```

### 查询作业状态
```bash
GET /api/jobs/:id
```

响应:
```json
{
  "id": "uuid-string",
  "image_url": "http://example.com/exam_paper.jpg",
  "status": "completed",
  "total_questions": 5,
  "completed_questions": 5,
  "total_score": 4.0,
  "correct_count": 4,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:35:00Z"
}
```

### 查询题目列表
```bash
GET /api/jobs/:id/questions
```

响应:
```json
[
  {
    "id": "uuid-string",
    "question_number": 1,
    "question_type": "choice",
    "question_text": "1. 计算：25 × 4 = ?",
    "user_answer": "100",
    "standard_answer": "100",
    "is_correct": true,
    "score": 1.0,
    "full_score": 1.0,
    "feedback": "回答正确！",
    "status": "completed"
  }
]
```

## 项目结构

```
homework-correction-service/
├── cmd/server/           # 服务入口
├── internal/
│   ├── client/            # 外部服务客户端
│   ├── config/            # 配置管理
│   ├── handler/           # HTTP处理器
│   ├── limiter/           # 限流器
│   ├── middleware/        # Gin中间件
│   ├── models/            # 数据模型
│   ├── repository/        # 数据库操作
│   └── service/           # 核心批改流程
├── pkg/utils/             # 工具函数
├── configs/               # 配置文件
├── scripts/               # 数据库脚本
└── tests/                 # 测试文件
```

## 外部服务

服务依赖以下外部API：

- **Layout服务**: 检测题目和作答区域 (QPS: 10)
- **OCR服务**: 识别图片中的文本 (QPS: 15)
- **解题服务**: 获取标准答案 (QPS: 5)
- **批改服务**: 对比答案判断对错 (QPS: 30)

## 设计特点

### 并发处理
- 一张图片的多道题目并行处理
- 使用Goroutine + Channel实现高效并发

### 限流策略
- 令牌桶算法限制每个服务的QPS
- 解题服务5 QPS为系统瓶颈，严格控制

### 容错机制
- 单题失败标记后继续处理其他题目
- 指数退避重试策略（1s, 2s, 4s）
- panic恢复防止整体服务崩溃

### 数据持久化
- MySQL存储作业和题目数据
- 支持历史查询和统计分析

## 开发命令

```bash
# 编译
make build

# 运行测试
make test

# 清理构建产物
make clean

# 直接运行
go run cmd/server/main.go
```

## 测试数据

预提供的测试图片URL：
- data 1: http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png
- data 2: https://oss-image.91jzx.cn/screen-check/66c2c5e6-60bf-408d-b0b9-72f5744387b0.png
- data 3: http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d95864e1.png

## License

MIT License
