package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func addSortOrderToItemsTable(ctx context.Context) error {
	if err := schema.Alter(ctx, "items", func(table *schema.Blueprint) {
		table.Integer("sort_order").Default(0)
		table.Index("collection_id", "sort_order")
	}); err != nil {
		return err
	}

	type itemRow struct {
		ID           int64
		CollectionID int64
	}
	items, err := db.Select[itemRow](ctx, "select id, collection_id from items order by collection_id, name, id")
	if err != nil {
		return err
	}

	var currentCollectionID int64
	sortOrder := 0
	for i, item := range items {
		if i == 0 || currentCollectionID != item.CollectionID {
			currentCollectionID = item.CollectionID
			sortOrder = 0
		}
		if _, err := db.Exec(ctx, "update items set sort_order = ? where id = ?", sortOrder, item.ID); err != nil {
			return err
		}
		sortOrder++
	}

	return nil
}
