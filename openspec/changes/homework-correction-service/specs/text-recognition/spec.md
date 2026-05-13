## ADDED Requirements

### Requirement: 调用OCR服务识别题目文本
系统 SHALL 调用外部OCR服务，识别每道题目区域内的文本内容。

#### Scenario: 成功识别题目文本
- **WHEN** 处理某道题目时
- **THEN** 调用OCR服务传入题目区域的bbox坐标
- **AND** 获取识别的题目文本和置信度

#### Scenario: OCR服务限流处理
- **WHEN** 调用OCR服务返回429错误
- **THEN** 使用指数退避策略重试(1s, 2s, 4s)
- **AND** 最多重试3次

#### Scenario: OCR识别失败
- **WHEN** OCR服务3次重试后仍失败
- **THEN** 标记该题目状态为 `failed`
- **AND** 记录错误原因，继续处理下一题

### Requirement: 调用OCR服务识别学生答案
系统 SHALL 调用外部OCR服务，识别每道题作答区域内的学生答案。

#### Scenario: 成功识别学生答案
- **WHEN** 题目文本识别成功后
- **THEN** 调用OCR服务传入作答区域的bbox坐标
- **AND** 获取识别的学生答案文本和置信度

#### Scenario: 作答区域为空
- **WHEN** OCR返回的学生答案文本为空字符串
- **THEN** 记录学生答案为""（空）
- **AND** 继续后续批改流程（批改时会判定为错误）

### Requirement: 文本识别并发控制
系统 SHALL 在多道题目间并行执行OCR识别，但控制并发数以遵守OCR服务的QPS限制(15)。

#### Scenario: 并行识别多道题目
- **WHEN** 一张作业包含多道题目
- **THEN** 系统并行发起OCR请求
- **AND** 通过令牌桶限流确保不超过15 QPS

#### Scenario: 限流等待机制
- **WHEN** 当前QPS已达上限
- **THEN** 后续OCR请求阻塞等待直到获得令牌
- **AND** 不丢弃任何请求

### Requirement: 识别结果持久化
系统 SHALL 将OCR识别结果保存到数据库。

#### Scenario: 保存题目文本
- **WHEN** 成功识别题目文本
- **THEN** 更新对应题目记录的question_text字段
- **AND** 记录识别置信度

#### Scenario: 保存学生答案
- **WHEN** 成功识别学生答案
- **THEN** 更新对应题目记录的user_answer字段
- **AND** 记录识别置信度
