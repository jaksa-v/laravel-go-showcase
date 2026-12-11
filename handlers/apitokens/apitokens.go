package apitokens

import (
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/apiauth"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	return inertia.Render("Settings/ApiToken", inertia.Props{"hasToken": user.APIToken != nil})
}

func Store(r *web.Request) *web.Response {
	token, err := apiauth.Issue(r, models.CurrentUser(r))
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "token", token)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	if err := apiauth.Revoke(r, models.CurrentUser(r)); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "API token revoked.")

	return web.Back()
}
