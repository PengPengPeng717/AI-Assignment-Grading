## Context

作业批改是教育场景的核心功能，流程涉及图片识别、文本提取、答案比对等多个环节，依赖外部AI服务。本项目需要构建一个高并发的HTTP后端服务，协调多个外部服务完成端到端的自动批改。

**约束条件**:
- 外部服务有严格的QPS限制（解题服务仅5 QPS，为最严格瓶颈）
- 单张图片包含3-8道题目，需并行处理
- 单题失败不能中断整体流程
- 支持1-5人同时使用（演示级别）
- 技术栈：Go + Gin + MySQL

## Goals / Non-Goals

**Goals:**
- 实现作业图片的自动批改全流程（提交→识别→批改→存储）
- 最大化利用外部服务QPS能力，缩短整体处理时间
- 单题失败容错，继续处理其他题目
- 支持结果持久化和历史查询
- 所有题型支持（包括主观题的参考评分）

**Non-Goals:**
- 本地图片预处理（旋转、去噪、增强）
- 用户身份认证和权限管理
- 大规模并发（100人以上）
- 实时推送批改进度
- 移动端适配

## Decisions

### 1. 并发模型：Goroutine + Channel 限流

**决策**: 使用Go原生Goroutine处理每道题的并行流程，通过带缓冲Channel实现令牌桶限流。

**理由**:
- 一图多题天然并行，Goroutine轻量级（~2KB）可轻松创建数十个
- Channel限流代码直观：`rateLimiter <- struct{}{}` 获取令牌，`<-rateLimiter` 释放令牌
- 相比线程池，Goroutine调度由Go runtime管理，更高效

**伪代码示意**:
```
for _, question := range questions {
    go func(q Question) {
        rateLimiter <- struct{}{}  // 获取令牌
        defer func() { <-rateLimiter }()  // 释放令牌
        processQuestion(q)
    }(question)
}
```

### 2. 处理流程：流水线模式

**决策**: 采用三阶段流水线：区域检测 → 并行处理（OCR+解题+批改） → 结果聚合

**理由**:
- Layout必须先执行（获取区域坐标后才能裁剪图片调用OCR）
- OCR、解题、批改相互依赖，必须串行执行
- 不同题目之间完全独立，可完全并行

**流程图**:
```
用户提交图片
    ↓
[同步] Layout服务 → 获取所有题目区域
    ↓
[并行] 对每道题:
    ├─ OCR服务 → 提取题目文本 + 学生答案
    ├─ 解题服务 → 获取标准答案
    └─ 批改服务 → 对比评分
    ↓
[聚合] 汇总结果 → 存储 → 返回
```

### 3. 数据库设计：三表结构

**决策**: 使用 `jobs`（作业）、`questions`（题目）、`external_calls`（外部调用日志）三表结构

**理由**:
- 作业与题目一对多，分离存储便于查询单题详情
- 外部调用日志独立，便于调试和重试
- MySQL JSON类型存储变长数据（bbox坐标、批改详情）

**Schema**:
```sql
jobs: id, image_url, status, total_questions, completed_questions, created_at, updated_at
questions: id, job_id, question_text, user_answer, standard_answer, is_correct, score, status
external_calls: id, job_id, question_id, service_name, request_payload, response_payload, duration_ms
```

### 4. 失败处理策略：标记继续

**决策**: 单题失败时标记状态为 `failed`，记录错误信息，继续处理其他题目

**理由**:
- 符合业务确认（用户选择A方案）
- 最大化成功批改的题目数量
- 最终结果中可区分"批改成功"和"批改失败"

### 5. 重试策略：指数退避

**决策**: 外部服务调用失败（429限流或5xx错误）时，使用指数退避重试3次

**理由**:
- 429错误表示QPS超限，立即重试会加剧问题，需要退避
- 3次重试后仍失败，判定为该题失败
- 退避间隔：1s → 2s → 4s

## Risks / Trade-offs

| 风险 | 缓解措施 |
|------|----------|
| **解题服务QPS过低**（5 QPS）成为系统瓶颈 | 单图8题需1.6秒理想完成；通过Goroutine并行让所有题目同时进入队列，最大化吞吐量；如批量作业可引入全局队列避免瞬间冲突破限 |
| **外部服务不稳定** | 指数退避重试3次；记录失败状态继续处理其他题目 |
| **长时间处理导致HTTP超时** | 异步架构设计：提交接口立即返回job_id；提供查询接口获取进度和结果；避免同步等待所有题目完成 |
| **MySQL连接池耗尽** | 合理配置连接池大小（MaxOpenConns=20）；使用连接复用；批处理插入题目记录 |
| **内存泄漏**（Goroutine过多） | 使用WaitGroup等待所有题目完成；限制每图并发数（如最多8个Goroutine，等于最大题目数） |

## Migration Plan

**部署步骤**:
1. 创建MySQL数据库，执行DDL建表
2. 配置外部服务Base URL和API Key
3. 编译Go二进制文件
4. 启动服务，执行健康检查 `GET /health`
5. 使用测试图片验证端到端流程

**回滚策略**:
- 无状态服务，直接停止旧版本启动新版本即可
- 数据库变更兼容，新增字段有默认值

## Open Questions

1. 是否需要限流总并发数（如同时最多处理N张图）？
2. 超时时间设置：单题超时、整图超时各多少秒？
3. 是否需要在结果中标注题目在图片中的位置（可视化展示）？
