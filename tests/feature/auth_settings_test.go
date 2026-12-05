package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"

	"app/database/factories"
	"app/tests"
)

func TestUsersCanRegisterAndAreNotRequiredToVerifyEmail(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Menu Admin"},
		"email":                 {"admin@example.com"},
		"password":              {"correct horse battery staple"},
		"password_confirmation": {"correct horse battery staple"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name":              "Menu Admin",
		"email":             "admin@example.com",
		"email_verified_at": nil,
	})
}

func TestUsersCanLogInAndLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.From("/login").Post("/login", url.Values{"email": {user.Email}, "password": {"wrong-password"}}).
		AssertRedirectBackWithErrors("email").
		AssertGuest()
}

func TestUsersCanUpdateProfileAndPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.From("/settings/profile").Patch("/settings/profile", url.Values{
		"name":  {"New Name"},
		"email": {"new@example.com"},
	}).AssertRedirectBack()
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "name": "New Name", "email": "new@example.com"})

	browser.From("/settings/password").Patch("/settings/password", url.Values{
		"current_password":      {"password"},
		"password":              {"a much better password"},
		"password_confirmation": {"a much better password"},
	}).AssertRedirectBack()

	client.NewBrowser().Post("/login", url.Values{"email": {"new@example.com"}, "password": {"a much better password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticated()
}

func TestAccountDeletionRequiresTheCurrentPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	browser := client.ActingAs(&user)

	browser.From("/settings/profile").DeleteJSON("/settings/profile", map[string]any{"password": "wrong-password"}).
		AssertInvalid("password")
	client.AssertDatabaseHas("users", db.Values{"id": user.ID})

	browser.DeleteJSON("/settings/profile", map[string]any{"password": "password"}).AssertRedirect("/")
	client.AssertDatabaseMissing("users", db.Values{"id": user.ID})
}
