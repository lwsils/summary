#!/bin/bash

# 开发环境一键启动脚本
# 同时启动前后端服务

set -e

# 获取项目根目录
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

echo "🚀 启动开发环境..."
echo "📁 项目目录: $PROJECT_ROOT"

# 检查是否安装了tmux或screen（可选）
if command -v tmux &> /dev/null; then
    echo "📺 使用tmux启动服务..."

    # 创建新的tmux会话
    tmux new-session -d -s "wrong-questions-dev"

    # 后端窗口
    tmux send-keys -t "wrong-questions-dev" "cd $PROJECT_ROOT/backend && go run cmd/main.go" C-m

    # 创建新窗口运行前端
    tmux new-window -t "wrong-questions-dev" -n "frontend"
    tmux send-keys -t "wrong-questions-dev:frontend" "cd $PROJECT_ROOT/frontend && npm run dev" C-m

    # 附加到会话
    echo "✅ 开发环境已启动!"
    echo "💡 使用以下命令管理:"
    echo "   - 查看服务: tmux attach -t wrong-questions-dev"
    echo "   - 切换窗口: Ctrl+B 然后按 0/1"
    echo "   - 退出会话: Ctrl+B 然后按 D"
    echo "   - 停止所有服务: tmux kill-session -t wrong-questions-dev"

    tmux attach -t "wrong-questions-dev"
else
    echo "ℹ️  提示: 未安装tmux，请在不同终端分别启动服务"
    echo ""
    echo "终端1 - 后端服务:"
    echo "  cd $PROJECT_ROOT/backend && go run cmd/main.go"
    echo ""
    echo "终端2 - 前端服务:"
    echo "  cd $PROJECT_ROOT/frontend && npm run dev"
fi
