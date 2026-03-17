package analysis

import (
	"context"
	"fmt"

	"github.com/lizhiwei/summary/ent"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

// Category业务逻辑

func (s *Service) CreateCategory(ctx context.Context, req *CreateCategoryRequest) (*ent.ErrorCategory, error) {
	input := &CreateCategoryInput{
		Name:        req.Name,
		ParentID:    req.ParentID,
		Description: req.Description,
	}

	return s.repo.CreateCategory(ctx, input)
}

func (s *Service) ListCategories(ctx context.Context) ([]*ent.ErrorCategory, error) {
	return s.repo.ListCategories(ctx)
}

func (s *Service) InitDefaultCategories(ctx context.Context) error {
	// 检查是否已经初始化
	count, err := s.repo.CountCategories(ctx)
	if err != nil {
		return err
	}

	if count > 0 {
		return fmt.Errorf("categories already initialized")
	}

	// 默认分类
	defaultCategories := []CreateCategoryInput{
		{Name: "计算错误", Description: "计算过程中的数值计算错误"},
		{Name: "概念理解错误", Description: "对数学概念理解不清楚"},
		{Name: "公式使用错误", Description: "公式记忆或应用错误"},
		{Name: "审题错误", Description: "题目理解偏差"},
		{Name: "方法选择错误", Description: "解题方法选择不当"},
		{Name: "粗心大意", Description: "非知识性错误"},
	}

	// 批量创建
	for _, cat := range defaultCategories {
		if _, err := s.repo.CreateCategory(ctx, &cat); err != nil {
			return err
		}
	}

	return nil
}

// Analysis业务逻辑

func (s *Service) AddErrorAnalysis(ctx context.Context, req *CreateAnalysisRequest) (*ent.QuestionErrorAnalysis, error) {
	input := &CreateAnalysisInput{
		QuestionID: req.QuestionID,
		CategoryID: req.CategoryID,
		Notes:      req.Notes,
	}

	return s.repo.CreateAnalysis(ctx, input)
}

func (s *Service) GetQuestionAnalysis(ctx context.Context, questionID int) ([]*ent.QuestionErrorAnalysis, error) {
	return s.repo.GetAnalysisByQuestionID(ctx, questionID)
}
