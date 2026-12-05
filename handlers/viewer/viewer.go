package viewer

import (
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type ViewerQuery struct {
	Screen *int64 `json:"screen"`
}

type StoreScreenInput struct {
	Name string `json:"name"`
}

func (f *StoreScreenInput) Rules() validation.Rules {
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

type StoreCollectionInput struct {
	Name      string      `json:"name"`
	PuffCount *string     `json:"puff_count"`
	Volume    *string     `json:"volume"`
	FontSize  *int16      `json:"font_size"`
	Image     *web.Upload `json:"image"`
	ColumnID  *int64      `json:"column_id"`
}

func (f *StoreCollectionInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Min(1), rule.Max(255)),
		rule.Field(&f.PuffCount, rule.Max(255)),
		rule.Field(&f.Volume, rule.Max(255)),
		rule.Field(&f.FontSize, rule.Min(10), rule.Max(80)),
		rule.Field(&f.Image, rule.Image, rule.Max(2048)),
		rule.Field(&f.ColumnID, model.Exists[models.Column]()),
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

func Index(r *web.Request) *web.Response {
	query, err := r.Query[ViewerQuery]()
	if err != nil {
		return web.Fail(err)
	}

	screens, err := model.Query[models.Screen]().OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	collections, err := actions.CollectionsWithItems(r)
	if err != nil {
		return web.Fail(err)
	}

	var screen *models.Screen
	var errorMessage *string
	if query.Screen != nil {
		loaded, err := actions.ScreenForDisplay(r, *query.Screen)
		if err == nil {
			screen = &loaded
		} else if db.IsNotFound(err) {
			message := fmt.Sprintf("Screen with ID %d was not found.", *query.Screen)
			errorMessage = &message
		} else {
			return web.Fail(err)
		}
	}

	return inertia.Render("Viewer/Index", inertia.Props{
		"screens":      screens,
		"collections":  collections,
		"screen":       screen,
		"errorMessage": errorMessage,
	})
}

func StoreScreen(r *web.Request) *web.Response {
	form, err := r.Validate[StoreScreenInput]()
	if err != nil {
		return web.Fail(err)
	}
	screen, err := actions.CreateScreen(r, form.Name)
	if err != nil {
		return web.Fail(err)
	}

	return web.Redirect(fmt.Sprintf("/?screen=%d", screen.ID))
}

func UpdateScreen(r *web.Request) *web.Response {
	screen, err := model.FromRoute[models.Screen](r, "screen")
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[StoreScreenInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.UpdateScreen(r, &screen, validation.Sometimes[string]{Present: true, Value: form.Name}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Screen updated.")
	return web.Back()
}

func DestroyScreen(r *web.Request) *web.Response {
	screen, err := model.FromRoute[models.Screen](r, "screen")
	if err != nil {
		return web.Fail(err)
	}
	if err := actions.DeleteScreen(r, &screen); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Screen deleted.")
	return web.Redirect("/viewer")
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

func StoreCollection(r *web.Request) *web.Response {
	form, err := r.Validate[StoreCollectionInput]()
	if err != nil {
		return web.Fail(err)
	}
	collection, err := actions.CreateCollection(r, form.Name, form.PuffCount, form.Volume, form.FontSize, form.Image)
	if err != nil {
		return web.Fail(err)
	}

	if form.ColumnID != nil {
		column, err := model.Find[models.Column](r, *form.ColumnID)
		if err != nil {
			return web.Fail(err)
		}
		if err := model.Update(r, &column, db.Values{"collection_id": collection.ID}); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Collection created.")
	return web.Back()
}

func UpdateCollection(r *web.Request) *web.Response {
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
