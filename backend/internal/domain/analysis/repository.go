package analysis

import (
	"context"

	"github.com/lizhiwei/summary/ent"
	"github.com/lizhiwei/summary/ent/questionerroranalysis"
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

// Category相关

func (r *Repository) CreateCategory(ctx context.Context, input *CreateCategoryInput) (*ent.ErrorCategory, error) {
	builder := r.client.ErrorCategory.Create().
		SetName(input.Name)

	if input.ParentID != nil {
		builder.SetParentID(*input.ParentID)
	}
	if input.Description != "" {
		builder.SetDescription(input.Description)
	}

	return builder.Save(ctx)
}

func (r *Repository) ListCategories(ctx context.Context) ([]*ent.ErrorCategory, error) {
	return r.client.ErrorCategory.Query().
		WithParent().
		WithChildren().
		All(ctx)
}

func (r *Repository) CountCategories(ctx context.Context) (int, error) {
	return r.client.ErrorCategory.Query().Count(ctx)
}

// Analysis相关

func (r *Repository) CreateAnalysis(ctx context.Context, input *CreateAnalysisInput) (*ent.QuestionErrorAnalysis, error) {
	builder := r.client.QuestionErrorAnalysis.Create().
		SetQuestionID(input.QuestionID).
		SetCategoryID(input.CategoryID)

	if input.Notes != "" {
		builder.SetNotes(input.Notes)
	}

	return builder.Save(ctx)
}

func (r *Repository) GetAnalysisByQuestionID(ctx context.Context, questionID int) ([]*ent.QuestionErrorAnalysis, error) {
	return r.client.QuestionErrorAnalysis.Query().
		Where(questionerroranalysis.QuestionID(questionID)).
		WithCategory().
		All(ctx)
}
