# OCR 方案说明

## 选择的方案：Tesseract OCR（免费开源）

### 为什么选择 Tesseract？

- ✅ **完全免费**：开源项目，无任何费用
- ✅ **日语支持好**：打印体日语识别准确率 90%+
- ✅ **本地部署**：无需网络调用，无限制
- ✅ **适合打印题目**：对清晰的打印文字识别效果很好
- ✅ **社区活跃**：Google 维护，更新频繁

### 适用场景

✅ 打印清晰的日语数学题目
✅ 扫描或拍照质量较好的图片
❌ 手写体识别（不支持）
❌ 复杂数学公式（支持有限）

## 安装指南

### macOS

```bash
# 方式1：使用安装脚本（推荐）
cd backend
./scripts/install-tesseract.sh

# 方式2：手动安装
brew install tesseract
brew install tesseract-lang  # 安装日语语言包
```

### Ubuntu/Debian

```bash
# 方式1：使用安装脚本
cd backend
./scripts/install-tesseract.sh

# 方式2：手动安装
sudo apt-get update
sudo apt-get install tesseract-ocr tesseract-ocr-jpn
```

### 验证安装

```bash
# 检查版本
tesseract --version

# 检查日语语言包
tesseract --list-langs | grep jpn
```

应该看到输出中包含 `jpn`。

## 使用方法

### 1. 命令行测试

```bash
# 基本用法
tesseract image.jpg output -l jpn

# 查看结果
cat output.txt

# 直接输出到终端
tesseract image.jpg stdout -l jpn
```

### 2. 在代码中使用

```go
import "github.com/lizhiwei/summary/internal/pkg/ocr"

// 创建OCR服务
ocrService := ocr.NewTesseractOCR()

// 识别图片
result, err := ocrService.RecognizeImage(ctx, "path/to/image.jpg")
if err != nil {
    log.Fatal(err)
}

fmt.Println("识别文本:", result.Text)
fmt.Println("数学公式:", result.Formulas)
```

### 3. 配置方式

在 `.env` 文件中：

```env
# OCR配置
OCR_PROVIDER=tesseract   # 使用tesseract（默认）
```

## 提高识别准确率的技巧

### 1. 图片预处理

对于拍照的图片，建议先进行预处理：

```bash
# 使用ImageMagick进行预处理
convert input.jpg \
  -resize 200% \           # 放大图片
  -type Grayscale \        # 转灰度
  -contrast-stretch 0 \    # 增强对比度
  output.jpg

# 然后再OCR
tesseract output.jpg result -l jpn
```

### 2. 图片要求

- ✅ 分辨率：至少 300 DPI
- ✅ 格式：JPG、PNG（推荐PNG）
- ✅ 对比度：黑字白底效果最好
- ✅ 倾斜度：尽量保持水平
- ❌ 避免模糊、反光、阴影

### 3. 数学公式识别

Tesseract 对数学公式识别有限，建议：

**方案A：保留原图**
- OCR只提取文字说明
- 数学公式部分保留原图显示
- 前端同时展示文字+原图

**方案B：手动输入**
- OCR识别后，用户手动修正公式部分
- 提供LaTeX编辑器

**方案C：混合方案**（推荐）
- 简单公式：Tesseract识别
- 复杂公式：保留原图或手动输入

## OCR处理流程

```
用户上传图片
    ↓
保存原图到 uploads/original/
    ↓
触发OCR任务（异步）
    ↓
Tesseract 识别
    ↓
提取文字和简单公式
    ↓
保存到数据库
    ↓
更新 ocr_status = completed
```

## 性能优化

### 1. 异步处理

OCR识别比较耗时（2-5秒），应该异步处理：

```go
// 上传时立即返回
question, _ := questionService.CreateQuestion(ctx, examID, file)

// 后台异步OCR
go func() {
    ocrService := ocr.NewTesseractOCR()
    result, err := ocrService.RecognizeImage(context.Background(), question.OriginalImagePath)
    if err != nil {
        // 更新状态为失败
        return
    }
    // 更新OCR结果到数据库
}()
```

### 2. 批量处理

如果有多张图片：

```bash
# 使用GNU parallel并行处理
find uploads/original -name "*.jpg" | parallel tesseract {} {.} -l jpn
```

## 替代方案（如果需要）

如果Tesseract效果不满意，可以考虑：

| 方案 | 免费额度 | 特点 |
|------|----------|------|
| **Google Cloud Vision** | 1000次/月 | 日语识别最准确 |
| **百度OCR** | 500次/天 | 有公式识别API |
| **Tesseract + 图片预处理** | 无限制 | 提高准确率 |

## 常见问题

### Q: 识别结果不准确怎么办？

A:
1. 检查图片质量（清晰度、对比度）
2. 对图片进行预处理（去噪、增强）
3. 确保安装了日语语言包
4. 考虑使用云端OCR服务

### Q: 能识别手写体吗？

A: Tesseract对手写体支持有限，建议：
- 使用Google Cloud Vision
- 或者要求学生只上传打印题目

### Q: 数学公式识别不准确？

A: Tesseract不擅长公式识别，建议：
- 保留原图，让用户查看
- 提供手动编辑功能
- 或使用百度公式识别API（付费）

### Q: 如何处理竖排文字？

A:
```bash
# 使用 --psm 参数
tesseract image.jpg output -l jpn --psm 5  # 竖排文字
```

## 总结

对于**打印的日语数学题目**，Tesseract是最佳免费方案：

- ✅ 文字部分识别准确
- ✅ 完全免费无限制
- ⚠️ 复杂公式建议保留原图
- ⚠️ 需要确保图片质量

如果后续需要更高的准确率，可以随时切换到云端OCR服务（只需修改配置）。
