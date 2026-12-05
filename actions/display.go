package actions

import (
	"context"

	"go.laravel.com/model"

	"app/models"
)

func orderItems(q *model.Builder[models.Item]) *model.Builder[models.Item] {
	return q.OrderBy("sort_order").OrderBy("name").OrderBy("id")
}

func screenQuery() *model.Builder[models.Screen] {
	return model.Query[models.Screen]().
		OrderBy("name").
		WithQuery("columns", func(q *model.Builder[models.Column]) *model.Builder[models.Column] {
			return q.OrderBy("id").WithQuery("collection.items", orderItems)
		})
}

func ScreensForDisplay(ctx context.Context) ([]models.Screen, error) {
	return screenQuery().Get(ctx)
}

func ScreenForDisplay(ctx context.Context, id any) (models.Screen, error) {
	return screenQuery().Find(ctx, id)
}

func collectionQuery() *model.Builder[models.Collection] {
	return model.Query[models.Collection]().
		OrderBy("name").
		WithQuery("items", orderItems).
		With("columns.screen")
}

func CollectionsForDisplay(ctx context.Context) ([]models.Collection, error) {
	return collectionQuery().Get(ctx)
}

func CollectionForDisplay(ctx context.Context, id any) (models.Collection, error) {
	return collectionQuery().Find(ctx, id)
}

func CollectionsWithItems(ctx context.Context) ([]models.Collection, error) {
	return model.Query[models.Collection]().
		OrderBy("name").
		WithQuery("items", orderItems).
		Get(ctx)
}
