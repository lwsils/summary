package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// WrongQuestion holds the schema definition for the WrongQuestion entity.
type WrongQuestion struct {
	ent.Schema
}

// Fields of the WrongQuestion.
func (WrongQuestion) Fields() []ent.Field {
	return []ent.Field{
		field.Int("exam_id").
			Comment("考试ID"),
		field.String("original_image_path").
			NotEmpty().
			Comment("原始图片路径"),
		field.Text("ocr_text").
			Optional().
			Comment("OCR提取的文字"),
		field.JSON("ocr_images", []string{}).
			Optional().
			Comment("OCR提取的图形/公式图片路径数组"),
		field.Enum("ocr_status").
			Values("pending", "processing", "completed", "failed").
			Default("pending").
			Comment("OCR处理状态"),
		field.Text("ocr_error").
			Optional().
			Comment("OCR错误信息"),
		field.Text("my_answer").
			Optional().
			Comment("我的答案"),
		field.Text("correct_answer").
			Optional().
			Comment("正确答案"),
		field.Enum("difficulty").
			Values("easy", "medium", "hard").
			Optional().
			Comment("难度"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now),
	}
}

// Edges of the WrongQuestion.
func (WrongQuestion) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("exam", Exam.Type).
			Ref("wrong_questions").
			Field("exam_id").
			Unique().
			Required(),
		edge.To("error_analysis", QuestionErrorAnalysis.Type),
		edge.To("ai_solution", AISolution.Type).
			Unique(),
		edge.To("review_records", ReviewRecord.Type),
	}
}

// Indexes of the WrongQuestion.
func (WrongQuestion) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("exam_id"),
	}
}
