package ocr

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// TesseractOCR Tesseract OCR实现（免费开源）
type TesseractOCR struct {
	language string // 语言包，默认 jpn（日语）
}

// NewTesseractOCR 创建Tesseract OCR实例
func NewTesseractOCR() *TesseractOCR {
	return &TesseractOCR{
		language: "jpn", // 日语
	}
}

// RecognizeImage 识别图片
func (t *TesseractOCR) RecognizeImage(ctx context.Context, imagePath string) (*OCRResult, error) {
	// 1. 识别日语文字
	text, err := t.RecognizeText(ctx, imagePath)
	if err != nil {
		return nil, err
	}

	// 2. 尝试识别数学公式（如果存在）
	// Tesseract本身不太擅长公式识别，这里可以通过正则提取常见数学符号
	formulas := extractFormulas(text)

	return &OCRResult{
		Text:     text,
		Formulas: formulas,
		Images:   []string{},
	}, nil
}

// RecognizeText 只识别文字
func (t *TesseractOCR) RecognizeText(ctx context.Context, imagePath string) (string, error) {
	// 调用tesseract命令
	// tesseract image.jpg stdout -l jpn
	cmd := exec.CommandContext(ctx, "tesseract", imagePath, "stdout", "-l", t.language)

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("tesseract failed: %s, error: %w", stderr.String(), err)
	}

	text := stdout.String()
	// 清理多余的空行
	text = strings.TrimSpace(text)

	return text, nil
}

// RecognizeFormula 识别数学公式
// 注意：Tesseract对公式识别支持有限，建议配合其他方式
func (t *TesseractOCR) RecognizeFormula(ctx context.Context, imagePath string) ([]string, error) {
	text, err := t.RecognizeText(ctx, imagePath)
	if err != nil {
		return nil, err
	}

	return extractFormulas(text), nil
}

// extractFormulas 从文本中提取可能的数学公式
func extractFormulas(text string) []string {
	var formulas []string

	// 简单提取包含数学符号的行
	lines := strings.Split(text, "\n")
	mathSymbols := []string{"=", "+", "-", "×", "÷", "²", "³", "√", "∫", "∑", "∏", "α", "β", "γ", "π"}

	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}

		// 检查是否包含数学符号
		hasMathSymbol := false
		for _, symbol := range mathSymbols {
			if strings.Contains(line, symbol) {
				hasMathSymbol = true
				break
			}
		}

		if hasMathSymbol {
			formulas = append(formulas, line)
		}
	}

	return formulas
}
