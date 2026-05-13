# AI 作业批改面试题目文档

## 问题背景

作业批改是教育场景下的核心功能之一。用户上传需要批改的作业图片后，系统需要识别出题目并逐个进行批改，最终返回批改结果。

由于流程链路长、依赖外部服务多，整体处理耗时从数秒到数分钟不等。

## 可用工具

可调用四类 AI 能力服务 + 数据存储能力，各服务有独立 QPS 限制：

- **Layout 服务**：从图片检测每道题目、作答位置区域（bbox），QPS 限制：**10**
- **OCR 服务**：识别图片指定区域文本内容，QPS 限制：**15**
- **解题服务**：根据题目文本 / 图片获取标准答案，QPS 限制：**5**
- **批改服务**：对比用户答案与标准答案，判对错打分，QPS 限制：**30**
- **数据库**：支持本地数据库 / 内存模拟 Mock 数据

## 任务要求

设计并实现**作业批改后端 HTTP 服务**。

## 注意事项

1. 充分利用各服务 QPS 上限，设计高性能业务处理流程
2. 兼容原始拍照图片：不同格式、不同分辨率
3. 支持一张图片包含**多道题目**批量批改
4. 设计需结合：并发控制、任务拆分、结果聚合、错误重试等能力

## 交付建议

从服务整体设计、关键实现思路展开说明：

- 任务拆分策略
- 并发与 QPS 限流调度
- 多子任务结果聚合逻辑
- 异常场景错误重试、降级兜底

------

# 附录：Fake Exam 模拟试卷批改 API 文档

## 基础信息

- Base URL：`https://jzx-ai-lab-app-dev.91jzx.cn/exam`
- 协议：HTTP/HTTPS
- 数据格式：JSON

## 预提供测试图片地址

1. http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d20c1994.png
2. https://oss-image.91jzx.cn/screen-check/66c2c5e6-60bf-408d-b0b9-72f5744387b0.png
3. http://zstt-dual-mentor.oss-cn-hangzhou.aliyuncs.com/correction_inhouse_prod-enhanced_img_d95864e1.png

## 接口总览

表格







| 接口名称    | 请求方法 | 请求路径           | QPS 限制 |
| :---------- | :------- | :----------------- | :------- |
| Layout 服务 | POST     | `/exam/api/layout` | 10       |
| OCR 服务    | POST     | `/exam/api/ocr`    | 15       |
| 解题服务    | POST     | `/exam/api/solve`  | 5        |
| 批改服务    | POST     | `/exam/api/grade`  | 30       |

------

## 1. Layout 布局检测服务

### 功能说明

从图片中检测每道题目区域、学生作答区域的 bbox 坐标。

### 数据特征约定

- 单次返回题目数量：3~8 道
- 题目区域与作答区域**一一对应**
- 所有题目 bbox 互不交叉重叠
- 作答 bbox 完全包含在对应题目 bbox 内部

### 请求信息

- Method：POST
- Content-Type：`application/json`

### 请求参数

表格







| 字段         | 类型   | 必填   | 说明             |
| :----------- | :----- | :----- | :--------------- |
| image_url    | string | 二选一 | 图片远程 URL     |
| image_base64 | string | 二选一 | 图片 Base64 编码 |

### 请求示例

```
{
  "image_url": "http://example.com/exam_paper.jpg"
}
```

### 响应参数

| 字段            | 类型   | 说明                                                 |
| :-------------- | :----- | :--------------------------------------------------- |
| request_id      | string | 请求唯一 ID                                          |
| image_width     | int    | 图片宽度 (px)                                        |
| image_height    | int    | 图片高度 (px)                                        |
| subject         | string | 学科：math/chinese/english/physics/chemistry/biology |
| question_type   | string | 题型：choice/fill/short_answer/essay                 |
| regions         | array  | 检测区域列表                                         |
| process_time_ms | int    | 接口耗时 (ms)                                        |

#### regions 子项字段

| 字段          | 类型   | 说明                                   |
| :------------ | :----- | :------------------------------------- |
| region_id     | string | 区域唯一 ID                            |
| region_type   | string | 区域类型：question 题目 /answer 作答区 |
| bbox          | object | 边界框 `{x1,y1,x2,y2}`                 |
| confidence    | float  | 置信度 0~1                             |
| question_type | string | 仅题目区域有效，题型枚举               |

#### bbox 坐标规则

- x1,y1：左上角坐标
- x2,y2：右下角坐标
- 保证 `x2 > x1`、`y2 > y1`

### 响应示例

```
{
  "request_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
  "image_width": 1000,
  "image_height": 1500,
  "subject": "math",
  "question_type": "choice",
  "regions": [
    {
      "region_id": "def67890",
      "region_type": "answer",
      "bbox": {"x1": 120, "y1": 150, "x2": 400, "y2": 200},
      "confidence": 0.92,
      "question_type": null
    },
    {
      "region_id": "abc12345",
      "region_type": "question",
      "bbox": {"x1": 50, "y1": 80, "x2": 900, "y2": 250},
      "confidence": 0.95,
      "question_type": "choice"
    }
  ],
  "process_time_ms": 85
}
```

------

## 2. OCR 文字识别服务

### 功能说明

识别图片整图或指定 bbox 区域的文本内容。

### 请求信息

- Method：POST
- Content-Type：`application/json`

### 请求参数

| 字段         | 类型   | 必填   | 说明                       |
| :----------- | :----- | :----- | :------------------------- |
| image_url    | string | 二选一 | 图片 URL                   |
| image_base64 | string | 二选一 | 图片 Base64                |
| bbox         | object | 否     | 指定识别区域，不传识别整图 |

### 请求示例

```
{
  "image_url": "http://example.com/exam_paper.jpg",
  "bbox": {"x1": 50, "y1": 80, "x2": 900, "y2": 140}
}
```

### 响应示例

```
{
  "request_id": "b2c3d4e5-f6a7-8901-bcde-f23456789012",
  "result": {
    "text": "1. 计算：25 × 4 + 36 ÷ 6 = ?",
    "confidence": 0.96,
    "char_boxes": null
  },
  "process_time_ms": 62
}
```

------

## 3. 解题服务

### 功能说明

根据题目文本 / 题目图片，获取标准答案、解析、知识点等。

### 请求信息

- Method：POST
- Content-Type：`application/json`

### 请求参数

| 字段                  | 类型   | 必填   | 说明              |
| :-------------------- | :----- | :----- | :---------------- |
| question_text         | string | 三选一 | 题目文本          |
| question_image_url    | string | 三选一 | 题目图片 URL      |
| question_image_base64 | string | 三选一 | 题目图片 Base64   |
| subject               | string | 否     | 学科，默认 math   |
| question_type         | string | 否     | 题型，默认 choice |

### 响应参数

| 字段             | 类型   | 说明                   |
| :--------------- | :----- | :--------------------- |
| request_id       | string | 请求 ID                |
| standard_answer  | string | 标准答案               |
| answer_analysis  | string | 答案解析               |
| difficulty       | string | 难度：easy/medium/hard |
| knowledge_points | array  | 知识点列表             |
| process_time_ms  | int    | 接口耗时               |

### 响应示例

```
{
  "request_id": "c3d4e5f6-a7b8-9012-cdef-345678901234",
  "standard_answer": "106",
  "answer_analysis": "本题考查四则运算相关知识。根据题意分析，正确答案为106。",
  "difficulty": "easy",
  "knowledge_points": ["四则运算", "运算顺序", "整数计算"],
  "process_time_ms": 180
}
```

------

## 4. 批改服务

### 功能说明

对比学生答案与标准答案，自动判对错、打分、生成批改反馈。

### 请求信息

- Method：POST
- Content-Type：`application/json`

### 请求参数

| 字段            | 类型   | 必填 | 说明               |
| :-------------- | :----- | :--- | :----------------- |
| question_id     | string | 否   | 题目 ID            |
| question_text   | string | 否   | 题目文本           |
| question_type   | string | 否   | 题型，默认 choice  |
| user_answer     | string | 是   | 用户作答内容       |
| standard_answer | string | 是   | 标准答案           |
| full_score      | float  | 否   | 单题满分，默认 1.0 |

### 响应参数

| 字段            | 类型   | 说明         |
| :-------------- | :----- | :----------- |
| request_id      | string | 请求 ID      |
| is_correct      | bool   | 是否回答正确 |
| score           | float  | 实际得分     |
| full_score      | float  | 满分分值     |
| feedback        | string | 批改文字反馈 |
| process_time_ms | int    | 接口耗时     |

### 响应示例

```
{
  "request_id": "d4e5f6a7-b8c9-0123-def4-567890123456",
  "is_correct": true,
  "score": 5.0,
  "full_score": 5.0,
  "feedback": "回答正确！",
  "process_time_ms": 25
}
```

------

## 错误响应规范

### QPS 超限 429

```
{
  "detail": "QPS limit exceeded. Max 10 requests per second."
}
```

### 参数错误 400

```
{
  "detail": "必须提供image_url或image_base64"
}
```

### 通用错误格式

```
{
  "detail": "错误描述信息"
}
```

------

## 辅助接口

### 健康检查

- GET `/exam/health`

```
{
  "status": "healthy",
  "timestamp": 1706601234.567
}
```

### 文档入口

- API 首页：`GET /exam/`
- Swagger 文档：`GET /exam/docs`
- ReDoc 文档：`GET /exam/redoc`