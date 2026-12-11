package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createTasksTable(ctx context.Context) error {
	return schema.Create(ctx, "tasks", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("project_id").Constrained().CascadeOnDelete()
		table.String("title")
		table.Text("notes").Nullable()
		table.Enum("priority", "low", "medium", "high").Default("medium")
		table.Date("due_on").Nullable()
		table.Timestamp("completed_at").Nullable()
		table.Timestamps()

		table.Index("project_id", "completed_at")
	})
}
