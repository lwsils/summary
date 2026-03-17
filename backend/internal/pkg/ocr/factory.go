package ocr

import (
	"fmt"

	"github.com/lizhiwei/summary/internal/config"
)

// NewOCRService 根据配置创建OCR服务
func NewOCRService() (OCRService, error) {
	provider := config.AppConfig.OCR.Provider

	switch provider {
	case "tesseract":
		return NewTesseractOCR(), nil
	case "baidu":
		if config.AppConfig.OCR.APIKey == "" || config.AppConfig.OCR.Secret == "" {
			return nil, fmt.Errorf("baidu ocr requires api_key and secret")
		}
		return NewBaiduOCR(config.AppConfig.OCR.APIKey, config.AppConfig.OCR.Secret), nil
	default:
		// 默认使用免费的Tesseract
		return NewTesseractOCR(), nil
	}
}
