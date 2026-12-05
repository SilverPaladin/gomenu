package routes

import (
	"net/http"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	authhandlers "app/handlers/auth"
	"app/handlers/collections"
	"app/handlers/dashboard"
	"app/handlers/passwords"
	"app/handlers/screens"
	"app/handlers/settings"
	"app/handlers/verification"
	"app/handlers/viewer"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", viewer.Index)
	route.Get("/viewer", viewer.Index)

	route.Middleware(laravelauth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/login", authhandlers.ShowLogin).Name("login")
		route.Post("/login", authhandlers.Login)
		route.Get("/register", authhandlers.ShowRegister)
		route.Post("/register", authhandlers.Register)
		route.Get("/forgot-password", passwords.ShowForgotPassword)
		route.Post("/forgot-password", passwords.SendResetLink)
		route.Get("/reset-password/{token}", passwords.ShowResetPassword).Name("password.reset")
		route.Post("/reset-password", passwords.ResetPassword)
	})

	route.Middleware(laravelauth.Authenticate{}).Group(func(route *routing.Router) {
		route.Get("/verify-email", verification.Notice).Name("verification.notice")
		route.Post("/verify-email", verification.Resend).
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-resend"))
		route.Get("/verify-email/{id}/{hash}", verification.Verify).Name("verification.verify").
			Middleware(middleware.ThrottlePerMinute(6).WithBucket("verification-verify"))
		route.Get("/confirm-password", authhandlers.ShowConfirmPassword)
		route.Post("/confirm-password", authhandlers.ConfirmPassword)
		route.Post("/logout", authhandlers.Logout)

		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Post("/screens", screens.Store)
		route.Get("/screens/{screen}", screens.Show)
		route.Patch("/screens/{screen}", screens.Update)
		route.Delete("/screens/{screen}", screens.Destroy)
		route.Post("/screens/{screen}/columns", screens.StoreColumn)
		route.Patch("/columns/{column}", screens.UpdateColumn)
		route.Delete("/columns/{column}", screens.DestroyColumn)

		route.Post("/collections", collections.Store)
		route.Get("/collections/{collection}", collections.Show)
		route.Patch("/collections/{collection}", collections.Update)
		route.Delete("/collections/{collection}", collections.Destroy)
		route.Post("/collections/{collection}/items", collections.StoreItem)
		route.Patch("/collections/{collection}/items/order", collections.UpdateItemOrder)
		route.Patch("/items/{item}", collections.UpdateItem)
		route.Delete("/items/{item}", collections.DestroyItem)

		route.Get("/settings", func(*web.Request) *web.Response { return web.Redirect("/settings/profile") })
		route.Get("/settings/profile", settings.ShowProfile)
		route.Patch("/settings/profile", settings.UpdateProfile)
		route.Delete("/settings/profile", settings.DestroyProfile)
		route.Get("/settings/password", settings.ShowPassword)
		route.Patch("/settings/password", settings.UpdatePassword)
		route.Get("/settings/appearance", settings.ShowAppearance)
	})

	route.Post("/viewer/screens", viewer.StoreScreen)
	route.Patch("/viewer/screens/{screen}", viewer.UpdateScreen)
	route.Delete("/viewer/screens/{screen}", viewer.DestroyScreen)
	route.Post("/viewer/screens/{screen}/columns", viewer.StoreColumn)
	route.Patch("/viewer/columns/{column}", viewer.UpdateColumn)
	route.Delete("/viewer/columns/{column}", viewer.DestroyColumn)
	route.Post("/viewer/collections", viewer.StoreCollection)
	route.Patch("/viewer/collections/{collection}", viewer.UpdateCollection)
	route.Post("/viewer/collections/{collection}/items", viewer.StoreItem)
	route.Patch("/viewer/items/{item}", viewer.UpdateItem)
	route.Delete("/viewer/items/{item}", viewer.DestroyItem)

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	}).Without(middleware.ValidateCSRFToken{})
}
