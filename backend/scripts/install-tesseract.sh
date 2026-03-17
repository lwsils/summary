#!/bin/bash

# Tesseract OCR 安装脚本（支持日语）

set -e

echo "🔧 Installing Tesseract OCR..."

# 检测操作系统
if [[ "$OSTYPE" == "darwin"* ]]; then
    # macOS
    echo "📦 Detected macOS"

    # 检查是否安装了brew
    if ! command -v brew &> /dev/null; then
        echo "❌ Homebrew not found. Please install Homebrew first:"
        echo "   /bin/bash -c \"\$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)\""
        exit 1
    fi

    echo "📥 Installing tesseract via Homebrew..."
    brew install tesseract

    echo "📥 Installing Japanese language pack..."
    brew install tesseract-lang

elif [[ "$OSTYPE" == "linux-gnu"* ]]; then
    # Linux
    echo "📦 Detected Linux"

    if command -v apt-get &> /dev/null; then
        # Debian/Ubuntu
        echo "📥 Installing tesseract via apt..."
        sudo apt-get update
        sudo apt-get install -y tesseract-ocr tesseract-ocr-jpn
    elif command -v yum &> /dev/null; then
        # CentOS/RHEL
        echo "📥 Installing tesseract via yum..."
        sudo yum install -y tesseract tesseract-langpack-jpn
    else
        echo "❌ Unsupported Linux distribution"
        exit 1
    fi
else
    echo "❌ Unsupported operating system: $OSTYPE"
    exit 1
fi

# 验证安装
echo ""
echo "✅ Verifying installation..."
tesseract --version

echo ""
echo "📋 Checking Japanese language pack..."
tesseract --list-langs | grep jpn

if [ $? -eq 0 ]; then
    echo ""
    echo "🎉 Tesseract OCR with Japanese support installed successfully!"
    echo ""
    echo "Usage:"
    echo "  tesseract image.jpg output -l jpn"
else
    echo ""
    echo "⚠️  Japanese language pack not found!"
    echo "Please install manually:"
    echo "  macOS: brew install tesseract-lang"
    echo "  Ubuntu: sudo apt-get install tesseract-ocr-jpn"
fi
