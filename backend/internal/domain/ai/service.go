package ai

import (
	"context"
	"fmt"

	"github.com/lizhiwei/summary/ent"
	"github.com/lizhiwei/summary/internal/config"
)

type Service struct {
	repo *Repository
}

func NewService(repo *Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) GenerateSolution(ctx context.Context, questionID int) (*ent.AISolution, error) {
	// 检查AI功能是否开启
	if !config.AppConfig.AI.Enabled {
		return nil, fmt.Errorf("AI solution generation is disabled. Set AI_ENABLED=true in .env to enable")
	}

	// 检查错题是否存在
	_, err := s.repo.GetQuestionByID(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("question not found: %w", err)
	}

	// 检查是否已经有AI解答
	existing, _ := s.repo.GetSolutionByQuestionID(ctx, questionID)
	if existing != nil {
		return nil, fmt.Errorf("AI solution already exists for this question")
	}

	// 创建AI解答记录（状态为pending）
	input := &CreateSolutionInput{
		QuestionID:       questionID,
		SolutionText:     "",
		GenerationStatus: "pending",
	}

	solution, err := s.repo.CreateSolution(ctx, input)
	if err != nil {
		return nil, err
	}

	// TODO: 触发AI生成（异步）
	// if config.AppConfig.AI.Enabled {
	//     go s.generateAIContent(questionID)
	// }

	return solution, nil
}

func (s *Service) GetSolution(ctx context.Context, questionID int) (*ent.AISolution, error) {
	return s.repo.GetSolutionByQuestionID(ctx, questionID)
}

func (s *Service) RegenerateSolution(ctx context.Context, questionID int) (*ent.AISolution, error) {
	solution, err := s.repo.GetSolutionByQuestionID(ctx, questionID)
	if err != nil {
		return nil, fmt.Errorf("AI solution not found: %w", err)
	}

	// 更新状态为pending
	status := "pending"
	text := ""
	input := &UpdateSolutionInput{
		GenerationStatus: &status,
		SolutionText:     &text,
	}

	updatedSolution, err := s.repo.UpdateSolution(ctx, solution.ID, input)
	if err != nil {
		return nil, err
	}

	// TODO: 触发AI重新生成（异步）
	// go s.generateAIContent(questionID)

	return updatedSolution, nil
}

func (s *Service) UpdateSolution(ctx context.Context, id int, req *UpdateSolutionRequest) (*ent.AISolution, error) {
	status := "completed"
	input := &UpdateSolutionInput{
		SolutionText:     &req.SolutionText,
		Analysis:         &req.Analysis,
		KeyPoints:        req.KeyPoints,
		GenerationStatus: &status,
	}

	return s.repo.UpdateSolution(ctx, id, input)
}

// generateAIContent 生成AI内容（后台任务）
// TODO: 实现实际的AI调用
// func (s *Service) generateAIContent(questionID int) {
// 	// 1. 获取错题信息
// 	// 2. 调用AI API
// 	// 3. 更新解答内容
// }
