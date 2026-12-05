package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createItemsTable(ctx context.Context) error {
	return schema.Create(ctx, "items", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("collection_id").Constrained().CascadeOnDelete()
		table.String("name")
		table.Boolean("active").Default(true)
		table.Timestamps()
	})
}
