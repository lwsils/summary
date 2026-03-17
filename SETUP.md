# 错题管理系统 - 安装指南

## 项目简介

一个基于 Go + Echo + Ent + Vue 3 的数学错题管理系统，支持：
- 📝 考试和错题管理
- 📸 图片上传和OCR识别
- 🔍 错误分类和分析
- 🤖 AI智能解答

## 技术栈

### 后端
- **框架**: Echo (高性能Go Web框架)
- **ORM**: Ent (类型安全的ORM)
- **数据库**: MySQL 8.0+
- **语言**: Go 1.21+

### 前端
- **框架**: Vue 3 + TypeScript
- **UI库**: Element Plus
- **构建工具**: Vite
- **状态管理**: Pinia
- **路由**: Vue Router

## 项目结构

```
summary/
├── backend/              # 后端 (Go + Echo + Ent)
│   ├── cmd/             # 主程序入口
│   ├── ent/             # Ent ORM (自动生成)
│   │   └── schema/     # 数据模型定义
│   ├── internal/        # 内部代码
│   │   ├── config/     # 配置管理
│   │   ├── handler/    # API处理器
│   │   └── middleware/ # 中间件
│   ├── pkg/            # 公共包
│   ├── .env.example    # 环境变量示例
│   └── API.md          # API文档
├── frontend/            # 前端 (Vue 3 + TypeScript)
│   └── src/
│       ├── api/        # API接口封装
│       ├── views/      # 页面组件
│       ├── router/     # 路由配置
│       └── App.vue     # 根组件
├── database/            # 数据库设计
│   ├── schema.sql      # 数据库建表语句
│   └── README.md       # 数据库文档
├── scripts/             # 工具脚本
│   ├── generate-ent.sh # Ent代码生成
│   ├── init-db.sh      # 数据库初始化
│   ├── run-backend.sh  # 启动后端
│   └── dev.sh          # 开发环境启动
└── uploads/             # 上传文件目录
    ├── original/       # 原始图片
    └── ocr/            # OCR处理后的图片
```

## 快速开始

### 1. 环境要求

- Go 1.21 或更高版本
- Node.js 18 或更高版本
- MySQL 8.0 或更高版本

### 2. 数据库初始化

```bash
# 创建数据库
mysql -u root -p -e "CREATE DATABASE IF NOT EXISTS wrong_questions CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

# 或使用脚本（交互式）
./scripts/init-db.sh
```

### 3. 后端配置

```bash
cd backend

# 复制环境变量配置
cp .env.example .env

# 编辑.env文件，配置数据库连接
# DB_HOST=localhost
# DB_PORT=3306
# DB_USER=root
# DB_PASSWORD=your_password
# DB_NAME=wrong_questions

# 安装依赖
go mod tidy

# 生成Ent代码（已生成可跳过）
../scripts/generate-ent.sh

# 启动后端服务
go run cmd/main.go
```

后端服务将在 `http://localhost:8080` 启动

### 4. 前端配置

```bash
cd frontend

# 安装依赖
npm install

# 启动开发服务器
npm run dev
```

前端服务将在 `http://localhost:5173` 启动

### 5. 一键启动（需要tmux）

```bash
# 同时启动前后端
./scripts/dev.sh
```

## 使用说明

### 基本流程

1. **创建考试**
   - 访问首页，点击"新建考试"
   - 填写考试名称、日期等信息

2. **上传错题**
   - 进入考试详情页
   - 点击"上传错题"，选择题目图片
   - 系统会自动进行OCR识别（待实现）

3. **错误分析**
   - 点击错题查看详情
   - 添加错误分类（计算错误、概念理解错误等）
   - 填写分析备注

4. **AI解答**
   - 在错题详情页点击"生成解答"
   - AI将自动生成题目分析和解答步骤（待实现）

## API文档

详见 `backend/API.md`

## 开发指南

### 修改数据模型

1. 编辑 `backend/ent/schema/*.go` 文件
2. 运行 `./scripts/generate-ent.sh` 重新生成代码
3. 重启后端服务

### 添加新的API接口

1. 在 `backend/internal/handler/` 添加handler
2. 在 `backend/cmd/main.go` 注册路由
3. 在 `frontend/src/api/` 添加对应的API调用

## 待实现功能

- [ ] OCR服务集成
- [ ] AI解答服务集成
- [ ] 复习记录功能
- [ ] 统计分析图表
- [ ] 相似题目推荐

## 故障排查

### 后端启动失败

- 检查数据库连接配置
- 确保MySQL服务正在运行
- 查看 `.env` 文件配置是否正确

### 前端启动失败

- 删除 `node_modules` 重新安装
- 检查Node.js版本是否符合要求

### 图片无法显示

- 确保 `uploads/` 目录存在且有写入权限
- 检查后端服务是否正常运行

## License

MIT
