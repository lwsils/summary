package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// ReviewRecord holds the schema definition for the ReviewRecord entity.
type ReviewRecord struct {
	ent.Schema
}

// Fields of the ReviewRecord.
func (ReviewRecord) Fields() []ent.Field {
	return []ent.Field{
		field.Int("question_id").
			Comment("错题ID"),
		field.Time("review_date").
			Comment("复习日期"),
		field.Enum("mastery_level").
			Values("not_mastered", "partially_mastered", "mastered").
			Optional().
			Comment("掌握程度"),
		field.Text("notes").
			Optional().
			Comment("复习备注"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
	}
}

// Edges of the ReviewRecord.
func (ReviewRecord) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("question", WrongQuestion.Type).
			Ref("review_records").
			Field("question_id").
			Unique().
			Required(),
	}
}

// Indexes of the ReviewRecord.
func (ReviewRecord) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("question_id"),
		index.Fields("review_date"),
	}
}
