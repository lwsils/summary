package exam

import (
	"context"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"os"
	"path/filepath"
	"time"

	"github.com/lizhiwei/summary/ent"
	"github.com/lizhiwei/summary/internal/config"
	"github.com/lizhiwei/summary/internal/pkg/ocr"
)

type Service struct {
	repo         *Repository
	ocrProcessor *ocr.Processor
}

func NewService(repo *Repository) *Service {
	ocrProcessor, err := ocr.NewProcessor()
	if err != nil {
		log.Printf("Warning: Failed to initialize OCR processor: %v", err)
	}
	return &Service{
		repo:         repo,
		ocrProcessor: ocrProcessor,
	}
}

// Exam相关业务逻辑

func (s *Service) CreateExam(ctx context.Context, req *CreateExamRequest) (*ent.Exam, error) {
	input := &CreateExamInput{
		Name:        req.Name,
		Subject:     req.Subject,
		Description: req.Description,
	}

	if req.ExamDate != "" {
		examDate, err := time.Parse("2006-01-02", req.ExamDate)
		if err == nil {
			input.ExamDate = &examDate
		}
	}

	return s.repo.CreateExam(ctx, input)
}

func (s *Service) ListExams(ctx context.Context) ([]*ent.Exam, error) {
	return s.repo.ListExams(ctx)
}

func (s *Service) GetExam(ctx context.Context, id int) (*ent.Exam, error) {
	return s.repo.GetExamByID(ctx, id)
}

func (s *Service) UpdateExam(ctx context.Context, id int, req *UpdateExamRequest) (*ent.Exam, error) {
	input := &UpdateExamInput{
		Name:        req.Name,
		Subject:     req.Subject,
		Description: req.Description,
	}

	return s.repo.UpdateExam(ctx, id, input)
}

func (s *Service) DeleteExam(ctx context.Context, id int) error {
	return s.repo.DeleteExam(ctx, id)
}

// Question相关业务逻辑

func (s *Service) CreateQuestion(ctx context.Context, examID int, file *multipart.FileHeader) (*ent.WrongQuestion, error) {
	// 打开上传的文件
	src, err := file.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// 生成文件名
	ext := filepath.Ext(file.Filename)
	filename := fmt.Sprintf("%d_%s%s", time.Now().Unix(), generateRandomString(8), ext)
	uploadPath := filepath.Join(config.AppConfig.Upload.OriginalPath, filename)

	// 确保上传目录存在
	if err := os.MkdirAll(config.AppConfig.Upload.OriginalPath, 0755); err != nil {
		return nil, fmt.Errorf("failed to create upload directory: %w", err)
	}

	// 保存文件
	dst, err := os.Create(uploadPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, src); err != nil {
		return nil, fmt.Errorf("failed to save file: %w", err)
	}

	// 保存到数据库
	input := &CreateQuestionInput{
		ExamID:            examID,
		OriginalImagePath: uploadPath,
		OCRStatus:         "pending",
	}

	question, err := s.repo.CreateQuestion(ctx, input)
	if err != nil {
		// 删除已上传的文件
		os.Remove(uploadPath)
		return nil, err
	}

	// 触发OCR处理（异步）
	if s.ocrProcessor != nil {
		s.ocrProcessor.ProcessQuestion(question.ID, uploadPath)
	} else {
		log.Printf("Warning: OCR processor not available for question %d", question.ID)
	}

	return question, nil
}

func (s *Service) ListQuestions(ctx context.Context, examID *int) ([]*ent.WrongQuestion, error) {
	return s.repo.ListQuestions(ctx, examID)
}

func (s *Service) GetQuestion(ctx context.Context, id int) (*ent.WrongQuestion, error) {
	return s.repo.GetQuestionByID(ctx, id)
}

func (s *Service) UpdateQuestion(ctx context.Context, id int, req *UpdateQuestionRequest) (*ent.WrongQuestion, error) {
	input := &UpdateQuestionInput{
		MyAnswer:      req.MyAnswer,
		CorrectAnswer: req.CorrectAnswer,
		Difficulty:    req.Difficulty,
	}

	return s.repo.UpdateQuestion(ctx, id, input)
}

func (s *Service) DeleteQuestion(ctx context.Context, id int) error {
	// 获取错题信息
	question, err := s.repo.GetQuestionByID(ctx, id)
	if err != nil {
		return err
	}

	// 删除数据库记录
	if err := s.repo.DeleteQuestion(ctx, id); err != nil {
		return err
	}

	// 删除文件
	if question.OriginalImagePath != "" {
		os.Remove(question.OriginalImagePath)
	}

	return nil
}

// 工具函数

func generateRandomString(length int) string {
	const charset = "abcdefghijklmnopqrstuvwxyz0123456789"
	b := make([]byte, length)
	for i := range b {
		b[i] = charset[time.Now().UnixNano()%int64(len(charset))]
	}
	return string(b)
}
