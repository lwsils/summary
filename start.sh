#!/bin/bash

# 错题管理系统启动脚本

set -e

echo "================================="
echo "错题管理系统启动脚本"
echo "================================="

# 颜色输出
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
RED='\033[0;31m'
NC='\033[0m' # No Color

# 检查是否安装了必要的依赖
check_dependencies() {
    echo -e "\n${YELLOW}[1/5] 检查依赖...${NC}"

    # 检查Go
    if ! command -v go &> /dev/null; then
        echo -e "${RED}错误: 未安装Go，请先安装Go${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ Go已安装: $(go version)${NC}"

    # 检查Node.js
    if ! command -v node &> /dev/null; then
        echo -e "${RED}错误: 未安装Node.js，请先安装Node.js${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ Node.js已安装: $(node --version)${NC}"

    # 检查npm
    if ! command -v npm &> /dev/null; then
        echo -e "${RED}错误: 未安装npm，请先安装npm${NC}"
        exit 1
    fi
    echo -e "${GREEN}✓ npm已安装: $(npm --version)${NC}"

    # 检查MySQL
    if ! command -v mysql &> /dev/null; then
        echo -e "${YELLOW}警告: 未检测到mysql命令，请确保MySQL已启动${NC}"
    else
        echo -e "${GREEN}✓ MySQL已安装${NC}"
    fi

    # 检查Tesseract
    if ! command -v tesseract &> /dev/null; then
        echo -e "${YELLOW}警告: 未安装Tesseract OCR${NC}"
        echo -e "${YELLOW}  可以运行: cd backend/scripts && ./install-tesseract.sh${NC}"
    else
        echo -e "${GREEN}✓ Tesseract已安装: $(tesseract --version | head -1)${NC}"
    fi
}

# 创建必要的目录
create_directories() {
    echo -e "\n${YELLOW}[2/5] 创建必要的目录...${NC}"
    mkdir -p uploads/original
    mkdir -p uploads/ocr
    mkdir -p backend/tmp
    echo -e "${GREEN}✓ 目录创建完成${NC}"
}

# 安装后端依赖
install_backend_deps() {
    echo -e "\n${YELLOW}[3/5] 安装后端依赖...${NC}"
    cd backend

    if [ ! -f "go.mod" ]; then
        echo -e "${RED}错误: backend/go.mod不存在${NC}"
        exit 1
    fi

    go mod tidy
    echo -e "${GREEN}✓ 后端依赖安装完成${NC}"
    cd ..
}

# 安装前端依赖
install_frontend_deps() {
    echo -e "\n${YELLOW}[4/5] 安装前端依赖...${NC}"
    cd frontend

    if [ ! -f "package.json" ]; then
        echo -e "${RED}错误: frontend/package.json不存在${NC}"
        exit 1
    fi

    if [ ! -d "node_modules" ]; then
        echo "安装前端依赖（首次运行可能需要较长时间）..."
        npm install
    else
        echo "node_modules已存在，跳过安装"
    fi
    echo -e "${GREEN}✓ 前端依赖已就绪${NC}"
    cd ..
}

# 启动服务
start_services() {
    echo -e "\n${YELLOW}[5/5] 启动服务...${NC}"
    echo ""
    echo -e "${GREEN}========================================${NC}"
    echo -e "${GREEN}正在启动后端服务 (端口 8080)...${NC}"
    echo -e "${GREEN}正在启动前端服务 (端口 5173)...${NC}"
    echo -e "${GREEN}========================================${NC}"
    echo ""
    echo -e "${YELLOW}提示:${NC}"
    echo -e "  - 后端API: http://localhost:8080"
    echo -e "  - 前端界面: http://localhost:5173"
    echo -e "  - 按 Ctrl+C 停止所有服务"
    echo ""

    # 使用trap确保子进程被清理
    trap 'kill $(jobs -p) 2>/dev/null' EXIT

    # 启动后端
    cd backend
    go run cmd/main.go &
    BACKEND_PID=$!
    cd ..

    # 等待后端启动
    sleep 2

    # 启动前端
    cd frontend
    npm run dev &
    FRONTEND_PID=$!
    cd ..

    # 等待任一进程退出
    wait
}

# 主流程
main() {
    check_dependencies
    create_directories
    install_backend_deps
    install_frontend_deps
    start_services
}

main
