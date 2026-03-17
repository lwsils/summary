package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// QuestionErrorAnalysis holds the schema definition for the QuestionErrorAnalysis entity.
type QuestionErrorAnalysis struct {
	ent.Schema
}

// Fields of the QuestionErrorAnalysis.
func (QuestionErrorAnalysis) Fields() []ent.Field {
	return []ent.Field{
		field.Int("question_id").
			Comment("错题ID"),
		field.Int("category_id").
			Comment("错误分类ID"),
		field.Text("notes").
			Optional().
			Comment("分析备注"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the QuestionErrorAnalysis.
func (QuestionErrorAnalysis) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("question", WrongQuestion.Type).
			Ref("error_analysis").
			Field("question_id").
			Unique().
			Required(),
		edge.From("category", ErrorCategory.Type).
			Ref("question_analysis").
			Field("category_id").
			Unique().
			Required(),
	}
}

// Indexes of the QuestionErrorAnalysis.
func (QuestionErrorAnalysis) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("question_id"),
		index.Fields("category_id"),
	}
}
