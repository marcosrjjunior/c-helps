package migrations

import (
	"context"

	"go.laravel.com/schema"
	"go.laravel.com/session"
)

func createUsersTable(ctx context.Context) error {
	err := schema.Create(ctx, "users", func(table *schema.Blueprint) {
		table.ID()
		table.String("github_id").Unique()
		table.String("name")
		table.String("nickname")
		table.String("email").Nullable()
		table.String("avatar").Nullable()
		table.Integer("points").Default(0)
		table.RememberToken()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	return session.CreateTable(ctx)
}
