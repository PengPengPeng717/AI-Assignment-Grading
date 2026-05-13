## ADDED Requirements

### Requirement: 调用解题服务获取标准答案
系统 SHALL 调用外部解题服务，根据识别的题目文本获取该题的标准答案。

#### Scenario: 成功获取标准答案
- **WHEN** 题目文本识别成功后
- **THEN** 调用解题服务传入题目文本和学科类型
- **AND** 获取标准答案、答案解析、难度等级、知识点列表

#### Scenario: 解题服务限流处理
- **WHEN** 调用解题服务返回429错误
- **THEN** 使用指数退避策略重试(1s, 2s, 4s)
- **AND** 最多重试3次

#### Scenario: 解题服务完全失败
- **WHEN** 解题服务3次重试后仍失败
- **THEN** 标记该题目状态为 `failed`
- **AND** 记录错误原因，继续处理下一题

### Requirement: 解题服务QPS严格控制
系统 SHALL 严格控制解题服务调用频率，不超过5 QPS（系统瓶颈）。

#### Scenario: 全局QPS限制
- **WHEN** 系统处理多张作业的多道题目
- **THEN** 所有解题请求共享同一个限流器
- **AND** 确保全局不超过5请求/秒

#### Scenario: 解题请求排队
- **WHEN** 当前已有5个解题请求正在执行
- **THEN** 后续请求阻塞等待
- **AND** 按FIFO顺序依次执行

### Requirement: 答案数据持久化
系统 SHALL 将获取到的标准答案保存到数据库。

#### Scenario: 保存标准答案
- **WHEN** 成功获取标准答案
- **THEN** 更新对应题目记录的standard_answer字段
- **AND** 同时保存答案解析到analysis字段（可选）

#### Scenario: 保存知识点信息
- **WHEN** 解题服务返回知识点列表
- **THEN** 将知识点以JSON数组形式保存
- **AND** 可用于后续学情分析

### Requirement: 学科和题型传递
系统 SHALL 将Layout服务检测到的学科和题型信息传递给解题服务。

#### Scenario: 传递学科信息
- **WHEN** 调用解题服务时
- **THEN** 传入Layout检测到的学科（math/chinese/english等）
- **AND** 如未检测到，默认使用math

#### Scenario: 传递题型信息
- **WHEN** 调用解题服务时
- **THEN** 传入Layout检测到的题型（choice/fill/short_answer等）
- **AND** 如未检测到，默认使用choice
