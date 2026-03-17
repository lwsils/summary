# API 文档

## 基础信息

- 基础路径: `/api`
- 返回格式: JSON

### 响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

## 考试管理

### 创建考试
- **POST** `/api/exams`
- **请求体**:
```json
{
  "name": "期中考试",
  "exam_date": "2024-03-15",
  "subject": "math",
  "description": "初三上学期期中考试"
}
```

### 获取考试列表
- **GET** `/api/exams`

### 获取考试详情
- **GET** `/api/exams/:id`

### 更新考试
- **PUT** `/api/exams/:id`
- **请求体**: 同创建考试

### 删除考试
- **DELETE** `/api/exams/:id`

## 错题管理

### 上传错题
- **POST** `/api/questions`
- **请求方式**: `multipart/form-data`
- **参数**:
  - `exam_id`: 考试ID
  - `image`: 图片文件
- **说明**:
  - 图片上传后会自动触发OCR识别（异步处理）
  - OCR状态包括: `pending`（待处理）、`processing`（处理中）、`completed`（已完成）、`failed`（失败）

### 获取错题列表
- **GET** `/api/questions`
- **查询参数**:
  - `exam_id`: 按考试ID过滤（可选）

### 获取错题详情
- **GET** `/api/questions/:id`
- **返回**: 包含考试信息、OCR识别结果、错误分析、AI解答
- **响应示例**:
```json
{
  "id": 1,
  "exam_id": 1,
  "original_image_path": "/path/to/image.jpg",
  "ocr_status": "completed",
  "ocr_text": "OCR识别的题目文本",
  "ocr_images": ["path/to/formula1.png"],
  "ocr_error": null,
  "my_answer": "我的答案",
  "correct_answer": "正确答案",
  "difficulty": "medium"
}
```

### 更新错题
- **PUT** `/api/questions/:id`
- **请求体**:
```json
{
  "my_answer": "我的答案",
  "correct_answer": "正确答案",
  "difficulty": "medium"
}
```
- `difficulty`: `easy` | `medium` | `hard`

### 删除错题
- **DELETE** `/api/questions/:id`

## 错误分类

### 创建错误分类
- **POST** `/api/categories`
- **请求体**:
```json
{
  "name": "计算错误",
  "parent_id": null,
  "description": "计算过程中的数值计算错误"
}
```

### 获取错误分类列表
- **GET** `/api/categories`

### 初始化默认分类
- **POST** `/api/categories/init`
- **说明**: 创建6个默认错误分类

### 添加错误分析
- **POST** `/api/categories/analysis`
- **请求体**:
```json
{
  "question_id": 1,
  "category_id": 1,
  "notes": "二次函数顶点公式记错了"
}
```

### 获取错题的错误分析
- **GET** `/api/categories/analysis/:id`
- **参数**: `:id` - 错题ID

## AI解答

### 生成AI解答
- **POST** `/api/ai/questions/:id/solution`
- **参数**: `:id` - 错题ID
- **说明**: 为错题生成AI解答（异步）

### 获取AI解答
- **GET** `/api/ai/questions/:id/solution`
- **参数**: `:id` - 错题ID

### 重新生成AI解答
- **PUT** `/api/ai/questions/:id/solution/regenerate`
- **参数**: `:id` - 错题ID

### 更新AI解答
- **PUT** `/api/ai/solutions/:id`
- **参数**: `:id` - 解答ID
- **请求体**:
```json
{
  "solution_text": "详细解答步骤...",
  "analysis": "题目分析...",
  "key_points": ["二次函数", "顶点公式", "配方法"]
}
```

## 静态文件

### 访问上传的图片
- **GET** `/uploads/original/{filename}`
- **GET** `/uploads/ocr/{filename}`

## 错误代码

- `0`: 成功
- `400`: 请求参数错误
- `500`: 服务器内部错误

## 使用流程示例

### 1. 创建考试并添加错题

```bash
# 1. 创建考试
curl -X POST http://localhost:8080/api/exams \
  -H "Content-Type: application/json" \
  -d '{"name": "期中考试", "subject": "math"}'

# 2. 上传错题图片
curl -X POST http://localhost:8080/api/questions \
  -F "exam_id=1" \
  -F "image=@question.jpg"

# 3. 添加错误分析
curl -X POST http://localhost:8080/api/categories/analysis \
  -H "Content-Type: application/json" \
  -d '{"question_id": 1, "category_id": 1, "notes": "计算失误"}'

# 4. 生成AI解答
curl -X POST http://localhost:8080/api/ai/questions/1/solution
```
