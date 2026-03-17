package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ErrorCategory holds the schema definition for the ErrorCategory entity.
type ErrorCategory struct {
	ent.Schema
}

// Fields of the ErrorCategory.
func (ErrorCategory) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").
			NotEmpty().
			Unique().
			Comment("分类名称"),
		field.Int("parent_id").
			Optional().
			Nillable().
			Comment("父分类ID"),
		field.Text("description").
			Optional().
			Comment("分类描述"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the ErrorCategory.
func (ErrorCategory) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("children", ErrorCategory.Type).
			From("parent").
			Field("parent_id").
			Unique(),
		edge.To("question_analysis", QuestionErrorAnalysis.Type),
	}
}

// Indexes of the ErrorCategory.
func (ErrorCategory) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("name").Unique(),
	}
}
