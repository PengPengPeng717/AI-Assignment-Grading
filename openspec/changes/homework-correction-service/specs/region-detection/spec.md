## ADDED Requirements

### Requirement: 调用Layout服务检测区域
系统 SHALL 调用外部Layout服务，从作业图片中检测出所有题目区域和作答区域的位置坐标。

#### Scenario: 成功检测区域
- **WHEN** 系统接收到有效的作业图片
- **THEN** 调用Layout服务获取所有题目区域(bbox)和作答区域(bbox)
- **AND** 解析响应获取每个区域的坐标(x1,y1,x2,y2)和置信度

#### Scenario: 区域一一对应关系验证
- **WHEN** Layout服务返回区域列表
- **THEN** 系统验证每个题目区域有且只有一个对应的作答区域
- **AND** 验证作答区域完全位于对应题目区域内

#### Scenario: Layout服务限流处理
- **WHEN** 调用Layout服务返回429错误(QPS超限)
- **THEN** 系统等待1秒后重试
- **AND** 最多重试3次

#### Scenario: Layout服务完全失败
- **WHEN** Layout服务调用3次重试后仍失败
- **THEN** 标记该作业任务失败
- **AND** 返回错误信息给查询接口

### Requirement: 区域数据持久化
系统 SHALL 将检测到的区域信息保存到数据库，建立题目与作答区域的对应关系。

#### Scenario: 保存检测到的区域
- **WHEN** 成功获取区域检测结果
- **THEN** 为每道题目创建数据库记录
- **AND** 保存题目区域坐标、作答区域坐标、检测置信度

#### Scenario: 记录题目顺序
- **WHEN** 保存多道题目区域
- **THEN** 记录每道题目的序号(1-N)
- **AND** 保持题目在图片中的相对顺序

### Requirement: 区域数量校验
系统 SHALL 校验检测结果的合理性。

#### Scenario: 题目数量在合理范围
- **WHEN** 检测到的题目数量在3-8道之间
- **THEN** 继续后续处理流程

#### Scenario: 题目数量异常
- **WHEN** 检测到的题目数量少于3道或多于8道
- **THEN** 记录警告日志但仍继续处理
- **AND** 保留实际检测到的数量
