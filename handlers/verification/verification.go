package verification

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Notice(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		return laravelauth.RedirectIntended("/dashboard")
	}
	if user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntended("/dashboard")
	}

	return inertia.Render("Auth/VerifyEmail", inertia.Props{"email": user.Email})
}

func Resend(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil || user.EmailVerifiedAt != nil {
		return laravelauth.RedirectIntended("/dashboard")
	}
	if err := laravelauth.SendVerificationLink(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "We've sent you a new verification link.")

	return web.Back()
}

func Verify(r *web.Request) *web.Response {
	if _, err := laravelauth.VerifyEmail[models.User](r); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Your email is verified.")

	return laravelauth.RedirectIntended("/dashboard")
}
