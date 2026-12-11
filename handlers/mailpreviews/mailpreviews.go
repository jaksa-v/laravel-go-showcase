package mailpreviews

import (
	"go.laravel.com/mail"
	"go.laravel.com/web"

	"app/mails"
	"app/models"
)

func Welcome(r *web.Request) *web.Response {
	email, err := mail.Render(r, mails.Welcome{User: *models.CurrentUser(r)})
	if err != nil {
		return web.Fail(err)
	}

	return web.HTML(email.HTML)
}
