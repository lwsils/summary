package app

import (
	"github.com/labstack/echo/v4"
)

// SetupRoutes 设置路由
func SetupRoutes(e *echo.Echo, container *Container) {
	// API路由组
	api := e.Group("/api")

	// 考试管理
	exams := api.Group("/exams")
	{
		exams.POST("", container.Exam.Handler.CreateExam)
		exams.GET("", container.Exam.Handler.ListExams)
		exams.GET("/:id", container.Exam.Handler.GetExam)
		exams.PUT("/:id", container.Exam.Handler.UpdateExam)
		exams.DELETE("/:id", container.Exam.Handler.DeleteExam)
	}

	// 错题管理
	questions := api.Group("/questions")
	{
		questions.POST("", container.Exam.Handler.CreateQuestion)
		questions.GET("", container.Exam.Handler.ListQuestions)
		questions.GET("/:id", container.Exam.Handler.GetQuestion)
		questions.PUT("/:id", container.Exam.Handler.UpdateQuestion)
		questions.DELETE("/:id", container.Exam.Handler.DeleteQuestion)
	}

	// 错误分类
	categories := api.Group("/categories")
	{
		categories.POST("", container.Analysis.Handler.CreateCategory)
		categories.GET("", container.Analysis.Handler.ListCategories)
		categories.POST("/init", container.Analysis.Handler.InitDefaultCategories)
		categories.POST("/analysis", container.Analysis.Handler.AddErrorAnalysis)
		categories.GET("/analysis/:id", container.Analysis.Handler.GetQuestionAnalysis)
	}

	// AI解答
	aiGroup := api.Group("/ai")
	{
		aiGroup.POST("/questions/:id/solution", container.AI.Handler.GenerateSolution)
		aiGroup.GET("/questions/:id/solution", container.AI.Handler.GetSolution)
		aiGroup.PUT("/questions/:id/solution/regenerate", container.AI.Handler.RegenerateSolution)
		aiGroup.PUT("/solutions/:id", container.AI.Handler.UpdateSolution)
	}
}
