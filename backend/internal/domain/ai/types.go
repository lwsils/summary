package ai

// Request types
type UpdateSolutionRequest struct {
	SolutionText string   `json:"solution_text"`
	Analysis     string   `json:"analysis"`
	KeyPoints    []string `json:"key_points"`
}

// Repository Input types
type CreateSolutionInput struct {
	QuestionID       int
	SolutionText     string
	GenerationStatus string
}

type UpdateSolutionInput struct {
	SolutionText     *string
	Analysis         *string
	KeyPoints        []string
	AIModel          *string
	GenerationStatus *string
}
