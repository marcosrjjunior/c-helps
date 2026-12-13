package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAnswersTable(ctx context.Context) error {
	err := schema.Create(ctx, "answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Integer("points").Default(0)
		table.Text("text")
		table.Timestamps()

		table.Index("question_id", "points")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "answer_votes", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("answer_id").Constrained().CascadeOnDelete()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.SmallInteger("value")
		table.Timestamps()

		table.Unique("answer_id", "user_id")
	})
}
