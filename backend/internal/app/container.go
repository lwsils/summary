package app

import (
	"log"

	"github.com/lizhiwei/summary/internal/domain/ai"
	"github.com/lizhiwei/summary/internal/domain/analysis"
	"github.com/lizhiwei/summary/internal/domain/exam"
)

// Container 依赖注入容器
type Container struct {
	// Domains
	Exam     *ExamDomain
	Analysis *AnalysisDomain
	AI       *AIDomain
}

// Domain modules
type ExamDomain struct {
	Repository *exam.Repository
	Service    *exam.Service
	Handler    *exam.Handler
}

type AnalysisDomain struct {
	Repository *analysis.Repository
	Service    *analysis.Service
	Handler    *analysis.Handler
}

type AIDomain struct {
	Repository *ai.Repository
	Service    *ai.Service
	Handler    *ai.Handler
}

// NewContainer 创建依赖注入容器
func NewContainer() (*Container, error) {
	container := &Container{}

	// 初始化 Exam 领域
	examRepo, err := exam.NewRepository()
	if err != nil {
		return nil, err
	}
	examService := exam.NewService(examRepo)
	examHandler := exam.NewHandler(examService)
	container.Exam = &ExamDomain{
		Repository: examRepo,
		Service:    examService,
		Handler:    examHandler,
	}
	log.Println("Exam domain initialized")

	// 初始化 Analysis 领域
	analysisRepo, err := analysis.NewRepository()
	if err != nil {
		return nil, err
	}
	analysisService := analysis.NewService(analysisRepo)
	analysisHandler := analysis.NewHandler(analysisService)
	container.Analysis = &AnalysisDomain{
		Repository: analysisRepo,
		Service:    analysisService,
		Handler:    analysisHandler,
	}
	log.Println("Analysis domain initialized")

	// 初始化 AI 领域
	aiRepo, err := ai.NewRepository()
	if err != nil {
		return nil, err
	}
	aiService := ai.NewService(aiRepo)
	aiHandler := ai.NewHandler(aiService)
	container.AI = &AIDomain{
		Repository: aiRepo,
		Service:    aiService,
		Handler:    aiHandler,
	}
	log.Println("AI domain initialized")

	return container, nil
}
