#!/bin/bash

# Ent代码生成脚本
# 用于根据schema生成Ent ORM代码

set -e

# 获取项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
BACKEND_DIR="$PROJECT_ROOT/backend"

echo "🚀 开始生成Ent代码..."
echo "📁 项目根目录: $PROJECT_ROOT"
echo "📁 后端目录: $BACKEND_DIR"

# 进入后端目录
cd "$BACKEND_DIR"

# 检查ent/schema目录是否存在
if [ ! -d "ent/schema" ]; then
    echo "❌ 错误: ent/schema 目录不存在"
    exit 1
fi

# 生成Ent代码
echo "📝 正在生成Ent代码..."
go run -mod=mod entgo.io/ent/cmd/ent generate ./ent/schema

if [ $? -eq 0 ]; then
    echo "✅ Ent代码生成成功!"
    echo "📦 生成的文件位于: $BACKEND_DIR/ent/"
else
    echo "❌ Ent代码生成失败"
    exit 1
fi

echo "🎉 完成!"
