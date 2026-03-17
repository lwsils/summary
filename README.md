# 错题管理系统

数学错题管理系统，支持OCR识别、错误分析和AI解答。

## 功能特性

- 📝 考试管理：创建和管理考试记录
- 📸 错题录入：上传错题图片，自动OCR识别
- 🔍 错误分析：多维度错误分类和追踪
- 🤖 AI解答：智能生成题目解析和最佳解法
- 📊 复习跟踪：记录复习情况，掌握学习进度

## 技术栈

### 后端
- Golang
- Gin (Web框架)
- GORM (ORM)
- MySQL

### 前端
- Vue 3
- Element Plus
- Vite

## 项目结构

```
.
├── backend/          # 后端代码
│   ├── cmd/         # 入口文件
│   ├── internal/    # 内部代码
│   │   ├── api/     # API handlers
│   │   ├── model/   # 数据模型
│   │   ├── service/ # 业务逻辑
│   │   └── config/  # 配置
│   └── pkg/         # 公共包
├── frontend/        # 前端代码
├── database/        # 数据库设计
├── uploads/         # 上传文件
│   ├── original/   # 原始图片
│   └── ocr/        # OCR提取的图片
└── README.md
```

## 快速开始

### 前置要求
- Go 1.21+
- Node.js 18+
- MySQL 8.0+

### 数据库初始化
```bash
mysql -u root -p < database/schema.sql
```

### 后端启动
```bash
cd backend
go mod download
go run cmd/main.go
```

### 前端启动
```bash
cd frontend
npm install
npm run dev
```

## 开发计划

- [x] 数据库设计
- [ ] 后端框架搭建
- [ ] 前端框架搭建
- [ ] OCR服务集成
- [ ] AI解答服务集成
- [ ] 核心功能开发

## License

MIT
