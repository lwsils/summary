# 错题管理系统数据库设计

## 概述
这是一个数学错题管理系统的数据库设计，支持考试管理、错题录入、OCR识别、错误分析和AI解答等功能。

## 数据库表结构

### 1. exams (考试表)
存储考试基本信息

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| name | VARCHAR(255) | 考试名称 |
| exam_date | DATE | 考试日期 |
| subject | VARCHAR(100) | 科目，默认math |
| description | TEXT | 考试描述 |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### 2. wrong_questions (错题表)
存储错题详细信息

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| exam_id | BIGINT | 考试ID（外键） |
| original_image_path | VARCHAR(500) | 原始图片路径 |
| ocr_text | TEXT | OCR提取的文字 |
| ocr_images | JSON | OCR提取的图形/公式图片路径数组 |
| ocr_status | ENUM | OCR处理状态: pending/processing/completed/failed |
| ocr_error | TEXT | OCR错误信息 |
| my_answer | TEXT | 我的答案 |
| correct_answer | TEXT | 正确答案 |
| difficulty | ENUM | 难度: easy/medium/hard |
| created_at | TIMESTAMP | 创建时间 |
| updated_at | TIMESTAMP | 更新时间 |

### 3. error_categories (错误分类表)
定义错误类型分类

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| name | VARCHAR(100) | 分类名称（唯一） |
| parent_id | BIGINT | 父分类ID（支持层级） |
| description | TEXT | 分类描述 |
| created_at | TIMESTAMP | 创建时间 |

**预置分类**：
- 计算错误
- 概念理解错误
- 公式使用错误
- 审题错误
- 方法选择错误
- 粗心大意

### 4. question_error_analysis (错题分析关联表)
错题与错误分类的多对多关系

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| question_id | BIGINT | 错题ID（外键） |
| category_id | BIGINT | 错误分类ID（外键） |
| notes | TEXT | 分析备注 |
| created_at | TIMESTAMP | 创建时间 |

### 5. ai_solutions (AI解答表)
存储AI生成的题目解答

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| question_id | BIGINT | 错题ID（外键） |
| solution_text | TEXT | AI生成的解答 |
| analysis | TEXT | 题目分析 |
| key_points | JSON | 关键知识点 |
| ai_model | VARCHAR(100) | 使用的AI模型 |
| generation_status | ENUM | 生成状态: pending/generating/completed/failed |
| created_at | TIMESTAMP | 创建时间 |

### 6. review_records (复习记录表)
追踪错题复习情况

| 字段 | 类型 | 说明 |
|------|------|------|
| id | BIGINT | 主键 |
| question_id | BIGINT | 错题ID（外键） |
| review_date | DATE | 复习日期 |
| mastery_level | ENUM | 掌握程度: not_mastered/partially_mastered/mastered |
| notes | TEXT | 复习备注 |
| created_at | TIMESTAMP | 创建时间 |

## 数据关系

```
exams (1) ----< (N) wrong_questions
                     |
                     +----< (N) question_error_analysis >---- (N) error_categories
                     |
                     +----(1:1)---- ai_solutions
                     |
                     +----< (N) review_records
```

## 使用说明

1. 导入数据库：
```bash
mysql -u username -p database_name < database/schema.sql
```

2. 关键设计特点：
   - 原始图片和OCR结果都保存，确保数据不丢失
   - OCR状态支持异步处理
   - 错误分类支持多维度分析
   - AI解答独立存储，可重新生成
   - 预留复习记录功能

## 后续优化方向

- 添加用户表支持多用户
- 添加知识点表建立知识图谱
- 添加相似题目推荐功能
- 统计分析视图
