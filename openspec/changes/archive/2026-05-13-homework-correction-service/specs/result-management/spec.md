## ADDED Requirements

### Requirement: 批改结果持久化存储
系统 SHALL 将所有批改结果保存到MySQL数据库，支持历史查询。

#### Scenario: 保存作业基本信息
- **WHEN** 作业提交时
- **THEN** 创建jobs表记录，包含job_id、image_url、status、创建时间

#### Scenario: 保存题目批改详情
- **WHEN** 每道题目批改完成后
- **THEN** 更新questions表记录，包含题目文本、学生答案、标准答案、对错、得分

#### Scenario: 更新作业完成状态
- **WHEN** 所有题目处理完成后（无论成功或失败）
- **THEN** 更新jobs表status为 `completed`
- **AND** 记录completed_questions数量

### Requirement: 作业结果查询
系统 SHALL 提供接口查询作业的完整批改结果。

#### Scenario: 查询作业概览
- **WHEN** 用户查询作业 `/api/jobs/{job_id}`
- **THEN** 返回作业状态、总题数、已完成题数、总得分

#### Scenario: 查询题目详情列表
- **WHEN** 作业状态为completed
- **THEN** 返回所有题目的详细信息（题目文本、学生答案、对错、得分、反馈）

#### Scenario: 查询单题详情
- **WHEN** 用户查询特定题目 `/api/jobs/{job_id}/questions/{question_id}`
- **THEN** 返回该题的完整批改信息

### Requirement: 失败题目标记
系统 SHALL 区分批改成功和批改失败的题目。

#### Scenario: 成功批改的题目
- **WHEN** 题目完整走完识别→解题→批改流程
- **THEN** 题目状态为 `completed`
- **AND** 包含完整的批改结果

#### Scenario: 处理失败的题目
- **WHEN** 某环节（OCR/解题/批改）失败后跳过
- **THEN** 题目状态为 `failed`
- **AND** 记录失败原因和环节
- **AND** 作业整体仍标记为completed

#### Scenario: 失败题目在结果中的展示
- **WHEN** 查询作业结果包含失败题目
- **THEN** 该题显示状态为"批改失败"
- **AND** 显示失败原因（如"解题服务不可用"）

### Requirement: 统计数据计算
系统 SHALL 自动计算作业的统计数据。

#### Scenario: 计算总分
- **WHEN** 所有题目处理完成后
- **THEN** 自动计算总分 = 所有题目得分之和
- **AND** 计算正确率 = 正确题数 / 总题数

#### Scenario: 按题型统计
- **WHEN** 查询作业结果
- **THEN** 返回各题型的正确率统计（如选择题正确率80%，填空题正确率60%）

### Requirement: 外部调用日志记录
系统 SHALL 记录所有外部服务调用的日志，便于调试和审计。

#### Scenario: 记录Layout服务调用
- **WHEN** 每次调用Layout服务
- **THEN** 记录请求参数、响应结果、耗时、是否成功

#### Scenario: 记录OCR服务调用
- **WHEN** 每次调用OCR服务
- **THEN** 记录题目ID、区域坐标、识别文本、耗时

#### Scenario: 记录解题和批改服务调用
- **WHEN** 每次调用解题或批改服务
- **THEN** 记录相关题目ID、请求/响应、耗时、重试次数

#### Scenario: 日志保留策略
- **WHEN** 外部调用日志记录后
- **THEN** 保留7天后自动清理（可配置）
- **AND** 避免数据库无限增长
