package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// AISolution holds the schema definition for the AISolution entity.
type AISolution struct {
	ent.Schema
}

// Fields of the AISolution.
func (AISolution) Fields() []ent.Field {
	return []ent.Field{
		field.Int("question_id").
			Comment("错题ID"),
		field.Text("solution_text").
			NotEmpty().
			Comment("AI生成的解答"),
		field.Text("analysis").
			Optional().
			Comment("题目分析"),
		field.JSON("key_points", []string{}).
			Optional().
			Comment("关键知识点"),
		field.String("ai_model").
			Optional().
			Comment("使用的AI模型"),
		field.Enum("generation_status").
			Values("pending", "generating", "completed", "failed").
			Default("pending").
			Comment("生成状态"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the AISolution.
func (AISolution) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("question", WrongQuestion.Type).
			Ref("ai_solution").
			Field("question_id").
			Unique().
			Required(),
	}
}

// Indexes of the AISolution.
func (AISolution) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("question_id"),
	}
}
