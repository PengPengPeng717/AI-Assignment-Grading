## ADDED Requirements

### Requirement: 调用批改服务对比答案
系统 SHALL 调用外部批改服务，将学生答案与标准答案进行对比，判断对错并给出评分。

#### Scenario: 成功批改并判定正确
- **WHEN** 题目文本、学生答案、标准答案都已获取
- **THEN** 调用批改服务传入用户答案和标准答案
- **AND** 获取批改结果（is_correct=true, score=满分）

#### Scenario: 成功批改并判定错误
- **WHEN** 学生答案与标准答案不匹配
- **THEN** 调用批改服务返回is_correct=false
- **AND** score=0（二元评分，无部分分）

#### Scenario: 批改服务限流处理
- **WHEN** 调用批改服务返回429错误
- **THEN** 使用指数退避策略重试(1s, 2s, 4s)
- **AND** 最多重试3次

#### Scenario: 批改服务完全失败
- **WHEN** 批改服务3次重试后仍失败
- **THEN** 标记该题目状态为 `failed`
- **AND** 记录错误原因

### Requirement: 二元评分规则
系统 SHALL 采用二元评分机制：全对得满分，其他情况得0分。

#### Scenario: 答案完全匹配
- **WHEN** 批改服务判定答案正确
- **THEN** 该题得分 = 满分分值（默认1.0）
- **AND** is_correct标记为true

#### Scenario: 答案不匹配或部分正确
- **WHEN** 学生答案与标准答案有任何差异
- **THEN** 该题得分 = 0
- **AND** is_correct标记为false
- **AND** 反馈信息说明答案错误

#### Scenario: 主观题批改
- **WHEN** 题型为简答题或作文题（主观题）
- **THEN** 批改服务给出参考评分
- **AND** 系统接受该评分结果（可能是部分分）

### Requirement: 批改服务高并发利用
系统 SHALL 充分利用批改服务的高QPS能力（30），并行处理多道题目。

#### Scenario: 并行批改多道题目
- **WHEN** 一张作业包含多道题目且都已获取标准答案
- **THEN** 并行发起批改请求
- **AND** 通过令牌桶限流确保不超过30 QPS

#### Scenario: 批改结果实时保存
- **WHEN** 每道题目批改完成后
- **THEN** 立即更新数据库中的is_correct、score、feedback字段
- **AND** 更新题目状态为 `completed`

### Requirement: 批改反馈记录
系统 SHALL 保存批改服务返回的详细反馈信息。

#### Scenario: 记录批改反馈
- **WHEN** 批改服务返回feedback字段
- **THEN** 保存到数据库feedback字段
- **AND** 可能包含"回答正确"、"答案错误，正确答案是xxx"等信息

#### Scenario: 记录满分分值
- **WHEN** 调用批改服务时可配置full_score
- **THEN** 保存实际使用的满分分值（默认1.0）
- **AND** 便于后续统计总分
