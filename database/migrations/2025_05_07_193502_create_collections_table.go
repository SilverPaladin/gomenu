package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createCollectionsTable(ctx context.Context) error {
	return schema.Create(ctx, "collections", func(table *schema.Blueprint) {
		table.ID()
		table.String("name")
		table.String("image").Nullable()
		table.String("image_name").Nullable()
		table.String("puff_count").Nullable()
		table.String("volume").Nullable()
		table.SmallInteger("font_size").Nullable()
		table.Timestamps()
	})
}
