package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/support"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"gomenu": support.Version, "laravel": laravel.Version})
}
