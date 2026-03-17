package ocr

import "context"

// OCRResult OCR识别结果
type OCRResult struct {
	Text     string   // 识别出的文本
	Formulas []string // 识别出的公式（LaTeX格式）
	Images   []string // 提取的图形路径
	RawData  string   // 原始返回数据（JSON）
}

// OCRService OCR服务接口
type OCRService interface {
	// RecognizeImage 识别图片
	RecognizeImage(ctx context.Context, imagePath string) (*OCRResult, error)

	// RecognizeFormula 识别数学公式
	RecognizeFormula(ctx context.Context, imagePath string) ([]string, error)

	// RecognizeText 只识别文字
	RecognizeText(ctx context.Context, imagePath string) (string, error)
}
