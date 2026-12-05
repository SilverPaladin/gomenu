package settings

import (
	laravelauth "go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type ProfileInput struct {
	Name  string `json:"name"`
	Email string `json:"email" transform:"lowercase"`
}

func (f *ProfileInput) Rules(r *web.Request) (validation.Rules, error) {
	user := models.CurrentUser(r)
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Email, rule.Required, rule.Email, rule.Max(255), model.Unique[models.User]().Ignore(user)),
	), nil
}

type PasswordInput struct {
	CurrentPassword string `json:"current_password"`
	Password        string `json:"password"`
}

func (f *PasswordInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.CurrentPassword, rule.Required, laravelauth.CurrentPassword),
		rule.Field(&f.Password, rule.Required, rule.Min(8), hash.Password, rule.Confirmed),
	)
}

type DeleteAccountInput struct {
	Password string `json:"password"`
}

func (f *DeleteAccountInput) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Password, rule.Required, laravelauth.CurrentPassword))
}

func ShowProfile(r *web.Request) *web.Response {
	return inertia.Render("Settings/Profile")
}

func UpdateProfile(r *web.Request) *web.Response {
	form, err := r.Validate[ProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	emailChanged := user.Email != form.Email
	values := db.Values{"name": form.Name, "email": form.Email}
	if emailChanged {
		values["email_verified_at"] = nil
	}
	if err := model.Update(r, user, values); err != nil {
		return web.Fail(err)
	}
	if emailChanged {
		if err := laravelauth.SendVerificationLink(r, user); err != nil {
			return web.Fail(err)
		}
	}

	inertia.Flash(r, "status", "Profile updated.")

	return web.Back()
}

func DestroyProfile(r *web.Request) *web.Response {
	_, err := r.Validate[DeleteAccountInput]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	if err := laravelauth.Logout(r); err != nil {
		return web.Fail(err)
	}
	if err := model.Delete(r, user); err != nil {
		return web.Fail(err)
	}

	inertia.ClearHistory(r)

	return web.Redirect("/")
}

func ShowPassword(r *web.Request) *web.Response {
	return inertia.Render("Settings/Password")
}

func UpdatePassword(r *web.Request) *web.Response {
	form, err := r.Validate[PasswordInput]()
	if err != nil {
		return web.Fail(err)
	}
	if err := laravelauth.UpdatePassword(r, form.Password); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", "Password updated.")

	return web.Back()
}

func ShowAppearance(r *web.Request) *web.Response {
	return inertia.Render("Settings/Appearance")
}
