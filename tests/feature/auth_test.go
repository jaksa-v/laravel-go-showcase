package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/mail"
	"go.laravel.com/mailtest"

	"app/database/factories"
	"app/mails"
	"app/tests"
)

func TestGuestsAreRedirectedToLogin(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}

func TestUsersCanRegister(t *testing.T) {
	client := tests.New(t)
	emails := mailtest.New(client)

	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"ADA@example.com"},
		"password":              {"correct-horse-battery"},
		"password_confirmation": {"correct-horse-battery"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", map[string]any{"email": "ada@example.com"})

	emails.AssertSent(func(m mails.Welcome, email *mail.Email) bool {
		return email.HasTo("ada@example.com")
	})
}

func TestRegistrationValidatesInput(t *testing.T) {
	client := tests.New(t)
	taken := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {""},
		"email":                 {taken.Email},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).AssertInvalid("name", "email", "password")
}

func TestUsersCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirect("/dashboard").
		AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestLoginIsThrottledAfterFiveFailures(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	for range 5 {
		client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).AssertInvalid("email")
	}

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertInvalidMessage("email", "Too many login attempts").
		AssertGuest()
}
