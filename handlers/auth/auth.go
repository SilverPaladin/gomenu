package auth

import (
	"errors"
	"strings"

	laravelauth "go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type LoginInput struct {
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
	Remember bool   `json:"remember"`
}

func (f *LoginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type RegisterInput struct {
	Name     string `json:"name"`
	Email    string `json:"email" transform:"lowercase"`
	Password string `json:"password"`
}

func (f *RegisterInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]()),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type ConfirmPasswordInput struct {
	Password string `json:"password"`
}

func (f *ConfirmPasswordInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, laravelauth.CurrentPassword))
}

func ShowLogin(r *web.Request) *web.Response {
	return inertia.Render("Auth/Login")
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[LoginInput]()
	if err != nil {
		return web.Fail(err)
	}

	limit := rate.PerMinute(5)
	key := "login:" + strings.ToLower(form.Email) + "|" + r.IP()
	if _, err := rate.Check(r, key, limit); err != nil {
		if tooMany, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			return web.Fail(tooMany.On("email", "Too many login attempts. Please try again later."))
		}
		return web.Fail(err)
	}

	if err := laravelauth.Attempt(r, form.Email, form.Password, form.Remember); err != nil {
		_ = rate.Hit(r, key, limit)
		return web.Fail(err)
	}
	_ = rate.Clear(r, key)

	return laravelauth.RedirectIntendedRoute("dashboard")
}

func ShowRegister(r *web.Request) *web.Response {
	return inertia.Render("Auth/Register")
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[RegisterInput]()
	if err != nil {
		return web.Fail(err)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	user := models.User{Name: form.Name, Email: form.Email, Password: hashed}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.Login(r, &user, false); err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.SendVerificationLink(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("dashboard")
}

func Logout(r *web.Request) *web.Response {
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

func ShowConfirmPassword(r *web.Request) *web.Response {
	return inertia.Render("Auth/ConfirmPassword")
}

func ConfirmPassword(r *web.Request) *web.Response {
	_, err := r.Validate[ConfirmPasswordInput]()
	if err != nil {
		return web.Fail(err)
	}

	r.Session().Put("auth.password_confirmed_at", date.Now(r).Unix())

	return laravelauth.RedirectIntendedRoute("dashboard")
}
