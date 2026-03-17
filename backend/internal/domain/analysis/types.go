package analysis

// Request types
type CreateCategoryRequest struct {
	Name        string `json:"name" validate:"required"`
	ParentID    *int   `json:"parent_id"`
	Description string `json:"description"`
}

type CreateAnalysisRequest struct {
	QuestionID int    `json:"question_id" validate:"required"`
	CategoryID int    `json:"category_id" validate:"required"`
	Notes      string `json:"notes"`
}

// Repository Input types
type CreateCategoryInput struct {
	Name        string
	ParentID    *int
	Description string
}

type CreateAnalysisInput struct {
	QuestionID int
	CategoryID int
	Notes      string
}
