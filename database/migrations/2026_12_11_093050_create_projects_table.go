package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createProjectsTable(ctx context.Context) error {
	return schema.Create(ctx, "projects", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Text("description").Nullable()
		table.Timestamp("archived_at").Nullable()
		table.Timestamps()

		table.Index("user_id", "archived_at")
	})
}
