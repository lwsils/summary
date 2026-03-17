#!/bin/bash

# 后端服务启动脚本

set -e

# 获取项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"

echo "🚀 启动后端服务..."
echo "📁 后端目录: $BACKEND_DIR"

# 进入后端目录
cd "$BACKEND_DIR"

# 检查.env文件
if [ ! -f ".env" ]; then
    echo "⚠️  警告: .env 文件不存在"
    echo "📋 正在创建 .env 文件..."
    cp .env.example .env
    echo "✅ 已创建 .env 文件，请编辑配置后再次运行"
    exit 1
fi

# 下载依赖
echo "📦 检查依赖..."
go mod tidy

# 运行服务
echo "🎯 启动服务..."
go run cmd/main.go
