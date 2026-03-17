-- 错题管理系统数据库设计
-- Database Schema for Wrong Questions Management System

-- 1. 考试表
CREATE TABLE exams (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(255) NOT NULL COMMENT '考试名称',
    exam_date DATE COMMENT '考试日期',
    subject VARCHAR(100) DEFAULT 'math' COMMENT '科目',
    description TEXT COMMENT '考试描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP
) COMMENT='考试表';

-- 2. 错题表
CREATE TABLE wrong_questions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    exam_id BIGINT NOT NULL COMMENT '考试ID',
    original_image_path VARCHAR(500) NOT NULL COMMENT '原始图片路径',
    ocr_text TEXT COMMENT 'OCR提取的文字',
    ocr_images JSON COMMENT 'OCR提取的图形/公式图片路径数组',
    ocr_status ENUM('pending', 'processing', 'completed', 'failed') DEFAULT 'pending' COMMENT 'OCR处理状态',
    ocr_error TEXT COMMENT 'OCR错误信息',
    my_answer TEXT COMMENT '我的答案',
    correct_answer TEXT COMMENT '正确答案',
    difficulty ENUM('easy', 'medium', 'hard') COMMENT '难度',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (exam_id) REFERENCES exams(id) ON DELETE CASCADE,
    INDEX idx_exam_id (exam_id)
) COMMENT='错题表';

-- 3. 错误分类表
CREATE TABLE error_categories (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    name VARCHAR(100) NOT NULL COMMENT '分类名称',
    parent_id BIGINT COMMENT '父分类ID',
    description TEXT COMMENT '分类描述',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    UNIQUE KEY uk_name (name),
    FOREIGN KEY (parent_id) REFERENCES error_categories(id) ON DELETE SET NULL
) COMMENT='错误分类表';

-- 错误分类预置数据
INSERT INTO error_categories (name, description) VALUES
('计算错误', '计算过程中的数值计算错误'),
('概念理解错误', '对数学概念理解不清楚'),
('公式使用错误', '公式记忆或应用错误'),
('审题错误', '题目理解偏差'),
('方法选择错误', '解题方法选择不当'),
('粗心大意', '非知识性错误');

-- 4. 错题分析关联表
CREATE TABLE question_error_analysis (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    question_id BIGINT NOT NULL COMMENT '错题ID',
    category_id BIGINT NOT NULL COMMENT '错误分类ID',
    notes TEXT COMMENT '分析备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (question_id) REFERENCES wrong_questions(id) ON DELETE CASCADE,
    FOREIGN KEY (category_id) REFERENCES error_categories(id) ON DELETE CASCADE,
    INDEX idx_question_id (question_id),
    INDEX idx_category_id (category_id)
) COMMENT='错题分析关联表';

-- 5. AI解答表
CREATE TABLE ai_solutions (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    question_id BIGINT NOT NULL COMMENT '错题ID',
    solution_text TEXT NOT NULL COMMENT 'AI生成的解答',
    analysis TEXT COMMENT '题目分析',
    key_points JSON COMMENT '关键知识点',
    ai_model VARCHAR(100) COMMENT '使用的AI模型',
    generation_status ENUM('pending', 'generating', 'completed', 'failed') DEFAULT 'pending',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (question_id) REFERENCES wrong_questions(id) ON DELETE CASCADE,
    INDEX idx_question_id (question_id)
) COMMENT='AI解答表';

-- 6. 复习记录表（可选，用于追踪复习情况）
CREATE TABLE review_records (
    id BIGINT PRIMARY KEY AUTO_INCREMENT,
    question_id BIGINT NOT NULL COMMENT '错题ID',
    review_date DATE NOT NULL COMMENT '复习日期',
    mastery_level ENUM('not_mastered', 'partially_mastered', 'mastered') COMMENT '掌握程度',
    notes TEXT COMMENT '复习备注',
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    FOREIGN KEY (question_id) REFERENCES wrong_questions(id) ON DELETE CASCADE,
    INDEX idx_question_id (question_id),
    INDEX idx_review_date (review_date)
) COMMENT='复习记录表';
