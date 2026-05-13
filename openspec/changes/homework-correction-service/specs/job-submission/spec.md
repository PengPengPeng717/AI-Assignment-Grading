## ADDED Requirements

### Requirement: 接收作业图片提交
系统 SHALL 提供HTTP接口接收用户上传的作业图片，支持通过URL或Base64编码两种方式提交。

#### Scenario: 通过URL提交作业图片
- **WHEN** 用户发送POST请求到 `/api/jobs` 并包含有效的图片URL
- **THEN** 系统创建批改任务并返回任务ID

#### Scenario: 通过Base64提交作业图片
- **WHEN** 用户发送POST请求到 `/api/jobs` 并包含Base64编码的图片数据
- **THEN** 系统创建批改任务并返回任务ID

#### Scenario: 提交参数缺失
- **WHEN** 用户发送POST请求但未提供图片URL或Base64数据
- **THEN** 系统返回400错误，提示必须提供图片

### Requirement: 异步任务创建
系统 SHALL 在接收到有效请求后立即返回任务ID，批改过程异步执行，不阻塞HTTP响应。

#### Scenario: 成功创建批改任务
- **WHEN** 用户提交有效的作业图片
- **THEN** 系统在200ms内返回包含job_id的响应
- **AND** 后台开始执行批改流程

#### Scenario: 任务状态初始为处理中
- **WHEN** 任务创建成功后
- **THEN** 任务状态初始化为 `processing`
- **AND** 记录创建时间戳

### Requirement: 任务查询
系统 SHALL 提供接口查询任务状态和批改结果。

#### Scenario: 查询任务进度
- **WHEN** 用户发送GET请求到 `/api/jobs/{job_id}`
- **THEN** 系统返回当前任务状态、完成进度、已批改题目数

#### Scenario: 查询不存在的任务
- **WHEN** 用户查询不存在的任务ID
- **THEN** 系统返回404错误

#### Scenario: 任务完成后的完整结果
- **WHEN** 任务状态变为 `completed`
- **THEN** 查询结果包含所有题目的批改详情（题目文本、学生答案、对错、得分）

### Requirement: 支持批量任务管理
系统 SHALL 能够并发处理多个用户提交的作业，每个任务独立执行。

#### Scenario: 多用户同时提交
- **WHEN** 最多5个用户同时提交作业
- **THEN** 系统为每个用户创建独立的任务
- **AND** 各任务并行执行，互不干扰
