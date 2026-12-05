package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createScreensTable(ctx context.Context) error {
	return schema.Create(ctx, "screens", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.Timestamps()
	})
}
