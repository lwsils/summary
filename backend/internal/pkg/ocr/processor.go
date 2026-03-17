package ocr

import (
	"context"
	"fmt"
	"log"

	"github.com/lizhiwei/summary/ent/wrongquestion"
	"github.com/lizhiwei/summary/internal/database"
)

// Processor 异步OCR处理器
type Processor struct {
	ocrService OCRService
}

// NewProcessor 创建OCR处理器
func NewProcessor() (*Processor, error) {
	ocrService, err := NewOCRService()
	if err != nil {
		return nil, err
	}
	return &Processor{
		ocrService: ocrService,
	}, nil
}

// ProcessQuestion 异步处理题目的OCR
func (p *Processor) ProcessQuestion(questionID int, imagePath string) {
	go func() {
		ctx := context.Background()

		// 更新状态为处理中
		if err := p.updateQuestionStatus(ctx, questionID, wrongquestion.OcrStatusProcessing, "", ""); err != nil {
			log.Printf("Failed to update question status to processing: %v", err)
			return
		}

		// 执行OCR识别
		result, err := p.ocrService.RecognizeImage(ctx, imagePath)
		if err != nil {
			log.Printf("OCR failed for question %d: %v", questionID, err)
			// 更新为失败状态
			p.updateQuestionStatus(ctx, questionID, wrongquestion.OcrStatusFailed, "", err.Error())
			return
		}

		// 更新OCR结果到数据库
		if err := p.updateQuestionOCRResult(ctx, questionID, result); err != nil {
			log.Printf("Failed to update OCR result for question %d: %v", questionID, err)
			p.updateQuestionStatus(ctx, questionID, wrongquestion.OcrStatusFailed, "", err.Error())
			return
		}

		log.Printf("OCR completed successfully for question %d", questionID)
	}()
}

// updateQuestionStatus 更新题目OCR状态
func (p *Processor) updateQuestionStatus(ctx context.Context, questionID int, status wrongquestion.OcrStatus, text, errorMsg string) error {
	client, err := database.GetEntClient()
	if err != nil {
		return err
	}

	update := client.WrongQuestion.UpdateOneID(questionID).
		SetOcrStatus(status)

	if text != "" {
		update = update.SetOcrText(text)
	}

	if errorMsg != "" {
		update = update.SetOcrError(errorMsg)
	}

	_, err = update.Save(ctx)
	return err
}

// updateQuestionOCRResult 更新题目的完整OCR结果
func (p *Processor) updateQuestionOCRResult(ctx context.Context, questionID int, result *OCRResult) error {
	client, err := database.GetEntClient()
	if err != nil {
		return err
	}

	update := client.WrongQuestion.UpdateOneID(questionID).
		SetOcrStatus(wrongquestion.OcrStatusCompleted).
		SetOcrText(result.Text)

	// 如果有图形/公式图片路径
	if len(result.Images) > 0 {
		update = update.SetOcrImages(result.Images)
	}

	_, err = update.Save(ctx)
	if err != nil {
		return fmt.Errorf("failed to update OCR result: %w", err)
	}

	return nil
}
