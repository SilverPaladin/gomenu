package screens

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

type StoreScreen struct {
	Name string `json:"name"`
}

func (f *StoreScreen) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)))
}

type UpdateScreen struct {
	Name string `json:"name"`
}

func (f *UpdateScreen) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)))
}

type StoreColumnInput struct {
	Name         string `json:"name"`
	CollectionID *int64 `json:"collection_id"`
}

func (f *StoreColumnInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)),
		rule.Field(&f.CollectionID, model.Exists[models.Collection]()),
	)
}

type UpdateColumnInput struct {
	Name         validation.Sometimes[string] `json:"name"`
	CollectionID validation.Sometimes[*int64] `json:"collection_id"`
}

func (f *UpdateColumnInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)),
		rule.Field(&f.CollectionID, model.Exists[models.Collection]()),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[StoreScreen]()
	if err != nil {
		return web.Fail(err)
	}
	screen, err := actions.CreateScreen(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/screens/%d", screen.ID))
}

func Show(r *web.Request) *web.Response {
	screen, err := actions.ScreenForDisplay(r, r.PathValue("screen"))
	if err != nil {
		return web.Fail(err)
	}
	collections, err := actions.CollectionsWithItems(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Screens/Edit", inertia.Props{
		"screen":      screen,
		"collections": collections,
	})
}

func Update(r *web.Request) *web.Response {
	screen, err := model.FromRoute[models.Screen](r, "screen")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateScreen]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateScreen(r, &screen, validation.Sometimes[string]{Present: true, Value: form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Screen updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	screen, err := model.FromRoute[models.Screen](r, "screen")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteScreen(r, &screen); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Screen deleted.")
	return web.Redirect("/dashboard")
}

func StoreColumn(r *web.Request) *web.Response {
	screen, err := model.FromRoute[models.Screen](r, "screen")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreColumnInput]()
	if err != nil {
		return web.Fail(err)
	}
	if _, err := actions.CreateColumn(r, &screen, form.Name, form.CollectionID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Column added.")
	return web.Back()
}

func UpdateColumn(r *web.Request) *web.Response {
	column, err := model.FromRoute[models.Column](r, "column")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[UpdateColumnInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateColumn(r, &column, form.Name, form.CollectionID); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Column updated.")
	return web.Back()
}

func DestroyColumn(r *web.Request) *web.Response {
	column, err := model.FromRoute[models.Column](r, "column")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteColumn(r, &column); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Column deleted.")
	return web.Back()
}
