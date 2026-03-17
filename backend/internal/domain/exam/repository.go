package exam

import (
	"context"

	"github.com/lizhiwei/summary/ent"
	"github.com/lizhiwei/summary/ent/exam"
	"github.com/lizhiwei/summary/ent/wrongquestion"
	"github.com/lizhiwei/summary/internal/database"
)

type Repository struct {
	client *ent.Client
}

func NewRepository() (*Repository, error) {
	client, err := database.GetEntClient()
	if err != nil {
		return nil, err
	}
	return &Repository{client: client}, nil
}

// Exam相关

func (r *Repository) CreateExam(ctx context.Context, input *CreateExamInput) (*ent.Exam, error) {
	builder := r.client.Exam.Create().
		SetName(input.Name)

	if input.ExamDate != nil {
		builder.SetExamDate(*input.ExamDate)
	}
	if input.Subject != "" {
		builder.SetSubject(input.Subject)
	}
	if input.Description != "" {
		builder.SetDescription(input.Description)
	}

	return builder.Save(ctx)
}

func (r *Repository) ListExams(ctx context.Context) ([]*ent.Exam, error) {
	return r.client.Exam.Query().
		Order(ent.Desc(exam.FieldCreatedAt)).
		All(ctx)
}

func (r *Repository) GetExamByID(ctx context.Context, id int) (*ent.Exam, error) {
	return r.client.Exam.Get(ctx, id)
}

func (r *Repository) UpdateExam(ctx context.Context, id int, input *UpdateExamInput) (*ent.Exam, error) {
	builder := r.client.Exam.UpdateOneID(id)

	if input.Name != nil {
		builder.SetName(*input.Name)
	}
	if input.Subject != nil {
		builder.SetSubject(*input.Subject)
	}
	if input.Description != nil {
		builder.SetDescription(*input.Description)
	}

	return builder.Save(ctx)
}

func (r *Repository) DeleteExam(ctx context.Context, id int) error {
	return r.client.Exam.DeleteOneID(id).Exec(ctx)
}

// Question相关

func (r *Repository) CreateQuestion(ctx context.Context, input *CreateQuestionInput) (*ent.WrongQuestion, error) {
	return r.client.WrongQuestion.Create().
		SetExamID(input.ExamID).
		SetOriginalImagePath(input.OriginalImagePath).
		SetOcrStatus(wrongquestion.OcrStatus(input.OCRStatus)).
		Save(ctx)
}

func (r *Repository) ListQuestions(ctx context.Context, examID *int) ([]*ent.WrongQuestion, error) {
	query := r.client.WrongQuestion.Query().
		WithExam().
		Order(ent.Desc(wrongquestion.FieldCreatedAt))

	if examID != nil {
		query = query.Where(wrongquestion.ExamID(*examID))
	}

	return query.All(ctx)
}

func (r *Repository) GetQuestionByID(ctx context.Context, id int) (*ent.WrongQuestion, error) {
	return r.client.WrongQuestion.Query().
		Where(wrongquestion.ID(id)).
		WithExam().
		WithErrorAnalysis(func(q *ent.QuestionErrorAnalysisQuery) {
			q.WithCategory()
		}).
		WithAiSolution().
		Only(ctx)
}

func (r *Repository) UpdateQuestion(ctx context.Context, id int, input *UpdateQuestionInput) (*ent.WrongQuestion, error) {
	builder := r.client.WrongQuestion.UpdateOneID(id)

	if input.OCRText != nil {
		builder.SetOcrText(*input.OCRText)
	}
	if input.OCRImages != nil {
		builder.SetOcrImages(input.OCRImages)
	}
	if input.OCRStatus != nil {
		builder.SetOcrStatus(wrongquestion.OcrStatus(*input.OCRStatus))
	}
	if input.OCRError != nil {
		builder.SetOcrError(*input.OCRError)
	}
	if input.MyAnswer != nil {
		builder.SetMyAnswer(*input.MyAnswer)
	}
	if input.CorrectAnswer != nil {
		builder.SetCorrectAnswer(*input.CorrectAnswer)
	}
	if input.Difficulty != nil {
		builder.SetDifficulty(wrongquestion.Difficulty(*input.Difficulty))
	}

	return builder.Save(ctx)
}

func (r *Repository) DeleteQuestion(ctx context.Context, id int) error {
	return r.client.WrongQuestion.DeleteOneID(id).Exec(ctx)
}
