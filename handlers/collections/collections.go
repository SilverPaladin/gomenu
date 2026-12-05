package collections

import (
	"fmt"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type StoreCollectionInput struct {
	Name string `json:"name"`
}

func (f *StoreCollectionInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)))
}

type UpdateCollectionInput struct {
	Name        validation.Sometimes[string]  `json:"name"`
	PuffCount   validation.Sometimes[*string] `json:"puff_count"`
	Volume      validation.Sometimes[*string] `json:"volume"`
	FontSize    validation.Sometimes[*int16]  `json:"font_size"`
	Image       *web.Upload                   `json:"image"`
	RemoveImage bool                          `json:"remove_image"`
}

func (f *UpdateCollectionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)),
		rule.Field(&f.PuffCount, rule.Max(255)),
		rule.Field(&f.Volume, rule.Max(255)),
		rule.Field(&f.FontSize, rule.Min(10), rule.Max(80)),
		rule.Field(&f.Image, rule.Image, rule.Max(2048)),
	)
}

type StoreItemInput struct {
	Name string `json:"name"`
}

func (f *StoreItemInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)))
}

type UpdateItemInput struct {
	Name   validation.Sometimes[string] `json:"name"`
	Active validation.Sometimes[bool]   `json:"active"`
}

func (f *UpdateItemInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)),
	)
}

type ReorderItemsInput struct {
	ItemIDs []int64 `json:"item_ids"`
}

func (f *ReorderItemsInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ItemIDs, rule.Required, rule.Distinct, rule.Each(rule.Required, model.Exists[models.Item]())),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCollectionInput]()
	if err != nil {
		return web.Fail(err)
	}
	collection, err := actions.CreateCollection(r, form.Name, nil, nil, nil, nil)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/collections/%d", collection.ID))
}

func Show(r *web.Request) *web.Response {
	collection, err := actions.CollectionForDisplay(r, r.PathValue("collection"))
	if err != nil {
		return web.Fail(err)
	}
	collections, err := actions.CollectionsWithItems(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Collections/Edit", inertia.Props{
		"collection":  collection,
		"collections": collections,
	})
}

func Update(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateCollectionInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateCollection(r, &collection, form.Name, form.PuffCount, form.Volume, form.FontSize, form.Image, form.RemoveImage); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Collection updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	collection, err := model.FromRoute[models.Collection](r, "collection")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteCollection(r, &collection); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Collection deleted.")
	return web.Redirect("/dashboard")
}
