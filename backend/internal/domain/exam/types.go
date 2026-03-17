package exam

import "time"

// Request types
type CreateExamRequest struct {
	Name        string `json:"name" validate:"required"`
	ExamDate    string `json:"exam_date"`
	Subject     string `json:"subject"`
	Description string `json:"description"`
}

type UpdateExamRequest struct {
	Name        *string `json:"name"`
	Subject     *string `json:"subject"`
	Description *string `json:"description"`
}

type UpdateQuestionRequest struct {
	MyAnswer      *string `json:"my_answer"`
	CorrectAnswer *string `json:"correct_answer"`
	Difficulty    *string `json:"difficulty"`
}

// Repository Input types
type CreateExamInput struct {
	Name        string
	ExamDate    *time.Time
	Subject     string
	Description string
}

type UpdateExamInput struct {
	Name        *string
	Subject     *string
	Description *string
}

type CreateQuestionInput struct {
	ExamID            int
	OriginalImagePath string
	OCRStatus         string
}

type UpdateQuestionInput struct {
	OCRText       *string
	OCRImages     []string
	OCRStatus     *string
	OCRError      *string
	MyAnswer      *string
	CorrectAnswer *string
	Difficulty    *string
}
