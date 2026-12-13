package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTagsTable(ctx context.Context) error {
	err := schema.Create(ctx, "tags", func(table *schema.Blueprint) {
		table.ID()
		table.String("name").Unique()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "question_tags", func(table *schema.Blueprint) {
		table.ForeignID("question_id").Constrained().CascadeOnDelete()
		table.ForeignID("tag_id").Constrained().CascadeOnDelete()

		table.Unique("question_id", "tag_id")
	})
}
