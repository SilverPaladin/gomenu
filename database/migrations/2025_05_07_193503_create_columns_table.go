package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createColumnsTable(ctx context.Context) error {
	return schema.Create(ctx, "columns", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("screen_id").Constrained().CascadeOnDelete()
		table.ForeignID("collection_id").Nullable().Constrained().NullOnDelete()
		table.String("name")
		table.Timestamps()
	})
}
