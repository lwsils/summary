package ai

import (
	"context"

	"github.com/lizhiwei/summary/ent"
	"github.com/lizhiwei/summary/ent/aisolution"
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

func (r *Repository) CreateSolution(ctx context.Context, input *CreateSolutionInput) (*ent.AISolution, error) {
	return r.client.AISolution.Create().
		SetQuestionID(input.QuestionID).
		SetSolutionText(input.SolutionText).
		SetGenerationStatus(aisolution.GenerationStatus(input.GenerationStatus)).
		Save(ctx)
}

func (r *Repository) GetSolutionByQuestionID(ctx context.Context, questionID int) (*ent.AISolution, error) {
	return r.client.AISolution.Query().
		Where(aisolution.QuestionID(questionID)).
		Only(ctx)
}

func (r *Repository) UpdateSolution(ctx context.Context, id int, input *UpdateSolutionInput) (*ent.AISolution, error) {
	builder := r.client.AISolution.UpdateOneID(id)

	if input.SolutionText != nil {
		builder.SetSolutionText(*input.SolutionText)
	}
	if input.Analysis != nil {
		builder.SetAnalysis(*input.Analysis)
	}
	if input.KeyPoints != nil {
		builder.SetKeyPoints(input.KeyPoints)
	}
	if input.AIModel != nil {
		builder.SetAiModel(*input.AIModel)
	}
	if input.GenerationStatus != nil {
		builder.SetGenerationStatus(aisolution.GenerationStatus(*input.GenerationStatus))
	}

	return builder.Save(ctx)
}

func (r *Repository) GetQuestionByID(ctx context.Context, id int) (*ent.WrongQuestion, error) {
	return r.client.WrongQuestion.Get(ctx, id)
}
