# 后端架构说明 - Domain Driven Design

## 架构概述

本项目采用 **Domain Driven Design (领域驱动设计)** 架构模式，按业务领域组织代码。

## 目录结构

```
backend/
├── cmd/
│   └── main.go                  # 应用程序入口
├── ent/
│   ├── schema/                  # Ent数据模型定义
│   └── [generated files]        # Ent自动生成的代码
├── internal/
│   ├── app/                     # 应用程序层
│   │   ├── container.go         # 依赖注入容器
│   │   └── router.go            # 路由配置
│   ├── config/                  # 配置管理
│   ├── middleware/              # 全局中间件
│   ├── domain/                  # 领域层（核心）
│   │   ├── exam/               # 考试领域
│   │   │   ├── types.go        # 领域类型定义
│   │   │   ├── repository.go   # 数据访问
│   │   │   ├── service.go      # 业务逻辑
│   │   │   └── handler.go      # HTTP接口
│   │   ├── analysis/           # 分析领域
│   │   └── ai/                 # AI服务领域
│   └── pkg/                     # 公共包
└── go.mod
```

## 领域划分

### 1. Exam Domain (考试领域)
- **职责**: 考试管理、错题管理、文件上传
- **实体**: Exam, WrongQuestion

### 2. Analysis Domain (分析领域)
- **职责**: 错误分类管理、错误分析
- **实体**: ErrorCategory, QuestionErrorAnalysis

### 3. AI Domain (AI服务领域)
- **职责**: AI解答生成和管理
- **实体**: AISolution

## Domain内部结构

每个Domain包含4个文件：

1. **types.go** - 类型定义
2. **repository.go** - 数据访问
3. **service.go** - 业务逻辑
4. **handler.go** - HTTP接口

## 数据流向

```
HTTP请求 → Handler → Service → Repository → Ent ORM → MySQL
```

## 优势

- ✅ 按业务领域组织，符合人的思维
- ✅ 相关代码都在一起，易于理解
- ✅ 高内聚低耦合
- ✅ 便于团队协作和微服务拆分

详细说明请查看完整文档。
