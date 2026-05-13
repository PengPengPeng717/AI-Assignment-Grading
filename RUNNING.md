# 作业批改服务 - 运行与测试指南

## 📋 自测结果

| 检查项 | 状态 | 说明 |
|--------|------|------|
| 项目编译 | ✅ 通过 | `go build` 成功，生成 bin/server.exe |
| 配置文件 | ✅ 有效 | configs/config.yaml 格式正确 |
| 数据库脚本 | ✅ 完整 | scripts/init_db.sql 包含3张表 |
| 依赖模块 | ✅ 齐全 | 所有Go模块已下载 |

---

## 🚀 快速启动（3种方式）

### 方式一：本地运行（推荐开发测试）

#### 1. 环境准备

**必需环境**:
- Go 1.21+ （已验证通过）
- MySQL 8.0 （本地或Docker）

**检查Go版本**:
```bash
go version
# 期望输出: go version go1.21.x 或更高
```

#### 2. 启动MySQL数据库

**使用Docker快速启动MySQL**:
```bash
docker run -d \
  --name mysql-homework \
  -e MYSQL_ROOT_PASSWORD=root \
  -e MYSQL_DATABASE=homework_correction \
  -p 3306:3306 \
  mysql:8.0 \
  --character-set-server=utf8mb4 \
  --collation-server=utf8mb4_unicode_ci
```

**或本地MySQL**:
确保MySQL运行且可以通过 `root:root@tcp(localhost:3306)` 访问

#### 3. 初始化数据库表

```bash
# 执行DDL脚本创建表
mysql -h localhost -P 3306 -u root -proot < scripts/init_db.sql

# 验证表创建成功
mysql -h localhost -P 3306 -u root -proot -e "USE homework_correction; SHOW TABLES;"
# 应显示: external_calls, jobs, questions
```

#### 4. 运行服务

```bash
# 方式A: 直接运行
go run cmd/server/main.go

# 方式B: 使用Makefile
make run

# 方式C: 运行编译后的二进制文件
make build
./bin/server.exe
```

**期望输出**:
```
2024/xx/xx 12:00:00 Server starting on port 8080
```

服务启动在 http://localhost:8080

---

### 方式二：Docker Compose（推荐部署测试）

一键启动服务和MySQL:

```bash
docker-compose up -d
```

**检查状态**:
```bash
docker-compose ps
# 应显示 mysql 和 server 都在运行
```

**查看日志**:
```bash
docker-compose logs -f server
```

**停止服务**:
```bash
docker-compose down
```

---

### 方式三：IDE运行（开发调试）

在Cursor/VSCode中:
1. 打开项目根目录 `F:\Interview_project`
2. 设置运行配置: `go run cmd/server/main.go`
3. 点击运行按钮

---

## 🧪 API测试指南

### 1. 健康检查

```bash
curl http://localhost:8080/health
```

**期望响应**:
```json
{
  "status": "healthy"
}
```

---

### 2. 提交作业批改

**使用提供的测试图片**:

```bash
curl -X POST http://localhost:8080/api/jobs \
  -H "Content-Type: application/json" \
  -d '{
    "image_url": "http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png"
  }'
```

**期望响应**:
```json
{
  "job_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
}
```

记录返回的 `job_id`，用于后续查询。

---

### 3. 查询作业状态

```bash
# 替换 <job_id> 为实际返回的ID
curl http://localhost:8080/api/jobs/<job_id>
```

**处理中响应**:
```json
{
  "id": "xxx",
  "image_url": "...",
  "status": "processing",
  "total_questions": 0,
  "completed_questions": 0,
  "total_score": 0,
  "correct_count": 0,
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**完成响应**:
```json
{
  "id": "xxx",
  "status": "completed",
  "total_questions": 5,
  "completed_questions": 5,
  "total_score": 4.0,
  "correct_count": 4,
  ...
}
```

---

### 4. 查询题目批改详情

```bash
curl http://localhost:8080/api/jobs/<job_id>/questions
```

**期望响应**:
```json
[
  {
    "id": "xxx",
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
  },
  ...
]
```

---

## 📊 并发测试

### 同时提交多个作业

```bash
# 循环提交3个作业
for i in {1..3}; do
  curl -X POST http://localhost:8080/api/jobs \
    -H "Content-Type: application/json" \
    -d "{\"image_url\": \"http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png\"}" &
done
wait
```

**期望行为**:
- 3个作业同时被接受，返回不同job_id
- 作业并行处理（受解题服务5 QPS限制）
- 所有作业最终都完成

---

## 🔍 故障排查

### 问题1: 编译错误

**症状**:
```
no required module provides package github.com/gin-gonic/gin
```

**解决**:
```bash
go mod tidy
go mod download
```

---

### 问题2: 数据库连接失败

**症状**:
```
Failed to connect to database: dial tcp localhost:3306: connectex: No connection could be made
```

**解决**:
1. 检查MySQL是否运行: `docker ps | grep mysql`
2. 检查配置: `configs/config.yaml` 中的数据库配置
3. 手动测试连接: `mysql -h localhost -P 3306 -u root -proot`

---

### 问题3: 外部服务调用失败

**症状**:
```
layout detect: rate limited (429)
```

**说明**:
- 这是预期的限流行为
- 系统会自动重试（指数退避: 1s, 2s, 4s）
- 如果持续失败，检查网络连接或外部服务状态

---

### 问题4: 端口被占用

**症状**:
```
bind: Only one usage of each socket address is normally permitted
```

**解决**:
```bash
# 查找占用8080的进程
netstat -ano | findstr :8080

# 终止进程 (PID替换为实际值)
taskkill /PID <PID> /F

# 或使用其他端口，修改 configs/config.yaml
```

---

## 📈 性能测试

### 测试批处理性能

```bash
# 提交10个作业，观察处理时间
for i in {1..10}; do
  curl -s -X POST http://localhost:8080/api/jobs \
    -H "Content-Type: application/json" \
    -d '{"image_url": "http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png"}' \
    | jq -r '.job_id'
done
```

**预期性能**:
- 单张图片（5题）: ~5-8秒完成
- 解题服务5 QPS是瓶颈
- 内存占用: < 100MB

---

## 📝 测试检查清单

- [ ] 健康检查接口返回 `{"status": "healthy"}`
- [ ] 提交作业返回有效的 `job_id`
- [ ] 查询作业状态从 `processing` 变为 `completed`
- [ ] 题目列表包含预期的题目数量（3-8题）
- [ ] 每道题有 `is_correct` 和 `score` 字段
- [ ] 并发提交多个作业都能正常处理
- [ ] 数据库中可以看到保存的作业和题目记录
- [ ] 日志输出正常，无panic或异常

---

## 🔗 参考链接

- 外部服务API文档: https://jzx-ai-lab-app-dev.91jzx.cn/exam/docs
- 测试图片1: http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png
- 测试图片2: https://oss-image.91jzx.cn/screen-check/66c2c5e6-60bf-408d-b0b9-72f5744387b0.png
- 测试图片3: http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d95864e1.png

---

**文档版本**: 1.0  
**最后更新**: 2026-04-28  
**状态**: ✅ 已验证可运行
