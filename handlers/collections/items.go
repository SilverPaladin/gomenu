package collections

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func StoreItem(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreItemInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateItem(r, &collection, form.Name); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item added.")
	return web.Back()
}

func UpdateItem(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateItemInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateItem(r, &item, form.Name, form.Active); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item updated.")
	return web.Back()
}

func DestroyItem(r *web.Request) *web.Response {
	item, err := model.FromRoute[models.Item](r, "item")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteItem(r, &item); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Item deleted.")
	return web.Back()
}

func UpdateItemOrder(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[ReorderItemsInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateItemOrder(r, &collection, form.ItemIDs); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Items reordered.")
	return web.Back()
}
