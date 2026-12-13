package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createQuestionsTable(ctx context.Context) error {
	return schema.Create(ctx, "questions", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("title").Index()
		table.Text("text")
		table.Timestamps()
	})
}
