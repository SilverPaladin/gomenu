package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"app/models"
)

func CreateScreen(ctx context.Context, name string) (models.Screen, error) {
	screen := models.Screen{Name: name}
	err := model.Create(ctx, &screen)

	return screen, err
}

func UpdateScreen(ctx context.Context, screen *models.Screen, name validation.Sometimes[string]) error {
	return model.Update(ctx, screen, db.Values{"name": name})
}

func DeleteScreen(ctx context.Context, screen *models.Screen) error {
	return model.Delete(ctx, screen)
}

func CreateColumn(ctx context.Context, screen *models.Screen, name string, collectionID *int64) (models.Column, error) {
	column := models.Column{ScreenID: screen.ID, CollectionID: collectionID, Name: name}
	err := model.Create(ctx, &column)

	return column, err
}

func UpdateColumn(ctx context.Context, column *models.Column, name validation.Sometimes[string], collectionID validation.Sometimes[*int64]) error {
	if id, present := collectionID.Get(); present && id != nil {
		if _, err := model.Find[models.Collection](ctx, *id); err != nil {
			return fmt.Errorf("load collection: %w", err)
		}
	}

	return model.Update(ctx, column, db.Values{
		"name":          name,
		"collection_id": collectionID,
	})
}

func DeleteColumn(ctx context.Context, column *models.Column) error {
	return model.Delete(ctx, column)
}

func CreateCollection(ctx context.Context, name string, puffCount, volume *string, fontSize *int16, image *web.Upload) (models.Collection, error) {
	collection := models.Collection{
		Name:      name,
		PuffCount: puffCount,
		Volume:    volume,
		FontSize:  fontSize,
	}

	if image != nil {
		path, err := image.Store(ctx, storage.Use("public"), "collection-images")
		if err != nil {
			return collection, fmt.Errorf("store collection image: %w", err)
		}
		collection.Image = &path
		collection.ImageName = &image.Name
	}

	err := model.Create(ctx, &collection)
	return collection, err
}

func UpdateCollection(ctx context.Context, collection *models.Collection, name validation.Sometimes[string], puffCount, volume validation.Sometimes[*string], fontSize validation.Sometimes[*int16], image *web.Upload, removeImage bool) error {
	values := db.Values{
		"name":       name,
		"puff_count": puffCount,
		"volume":     volume,
		"font_size":  fontSize,
	}

	if image != nil {
		path, err := image.Store(ctx, storage.Use("public"), "collection-images")
		if err != nil {
			return fmt.Errorf("store collection image: %w", err)
		}
		if collection.Image != nil {
			_ = storage.Use("public").Delete(ctx, *collection.Image)
		}
		values["image"] = path
		values["image_name"] = image.Name
	} else if removeImage && collection.Image != nil {
		_ = storage.Use("public").Delete(ctx, *collection.Image)
		values["image"] = nil
		values["image_name"] = nil
	}

	return model.Update(ctx, collection, values)
}

func DeleteCollection(ctx context.Context, collection *models.Collection) error {
	if collection.Image != nil {
		_ = storage.Use("public").Delete(ctx, *collection.Image)
	}

	return model.Delete(ctx, collection)
}

func CreateItem(ctx context.Context, collection *models.Collection, name string) (models.Item, error) {
	item := models.Item{CollectionID: collection.ID, Name: name}
	err := model.Create(ctx, &item)

	return item, err
}

func UpdateItem(ctx context.Context, item *models.Item, name validation.Sometimes[string], active validation.Sometimes[bool]) error {
	return model.Update(ctx, item, db.Values{
		"name":   name,
		"active": active,
	})
}

func DeleteItem(ctx context.Context, item *models.Item) error {
	return model.Delete(ctx, item)
}

func UpdateItemOrder(ctx context.Context, collection *models.Collection, itemIDs []int64) error {
	items, err := model.Query[models.Item]().WhereEq("collection_id", collection.ID).Get(ctx)
	if err != nil {
		return err
	}

	wanted := make(map[int64]bool, len(itemIDs))
	for _, id := range itemIDs {
		wanted[id] = true
	}
	valid := len(items) == len(itemIDs)
	if valid {
		for _, item := range items {
			if !wanted[item.ID] {
				valid = false
				break
			}
		}
	}
	if !valid {
		return &web.InputError{Fields: validation.Errors{{
			Field:    "item_ids",
			Messages: []string{"The item order must include exactly this collection's items."},
		}}}
	}

	return db.Transaction(ctx, func(ctx context.Context) error {
		for position, id := range itemIDs {
			if _, err := db.Exec(ctx, "update items set sort_order = ? where id = ?", position, id); err != nil {
				return err
			}
		}

		return nil
	})
}
