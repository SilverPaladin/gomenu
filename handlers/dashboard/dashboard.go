package dashboard

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/actions"
)

func Show(r *web.Request) *web.Response {
	screens, err := actions.ScreensForDisplay(r)
	if err != nil {
		return web.Fail(err)
	}
	collections, err := actions.CollectionsForDisplay(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"screens":     screens,
		"collections": collections,
	})
}
