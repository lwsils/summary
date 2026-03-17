#!/bin/bash

# 数据库初始化脚本
# 用于创建数据库和导入schema

set -e

# 获取项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DATABASE_DIR="$PROJECT_ROOT/database"

# 默认配置
DB_HOST="${DB_HOST:-localhost}"
DB_PORT="${DB_PORT:-3306}"
DB_USER="${DB_USER:-root}"
DB_NAME="${DB_NAME:-wrong_questions}"

echo "🗄️  数据库初始化"
echo "================================"
echo "主机: $DB_HOST:$DB_PORT"
echo "用户: $DB_USER"
echo "数据库: $DB_NAME"
echo "================================"

# 提示输入密码
read -sp "请输入MySQL密码: " DB_PASSWORD
echo ""

# 创建数据库
echo "📝 正在创建数据库..."
mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" -e "CREATE DATABASE IF NOT EXISTS $DB_NAME CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;"

if [ $? -eq 0 ]; then
    echo "✅ 数据库创建成功!"
else
    echo "❌ 数据库创建失败"
    exit 1
fi

# 导入schema（如果需要手动建表）
if [ -f "$DATABASE_DIR/schema.sql" ]; then
    echo "📦 正在导入数据库schema..."
    # mysql -h "$DB_HOST" -P "$DB_PORT" -u "$DB_USER" -p"$DB_PASSWORD" "$DB_NAME" < "$DATABASE_DIR/schema.sql"
    echo "ℹ️  提示: 使用Ent自动迁移，跳过手动导入schema"
fi

echo "🎉 数据库初始化完成!"
echo ""
echo "💡 提示:"
echo "   1. 请在 backend/.env 文件中配置数据库连接信息"
echo "   2. 运行后端服务时，Ent会自动创建表结构"
