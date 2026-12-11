package listeners

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type SendWelcomeEmail struct {
	User models.User `queue:"model"`
}

func QueueWelcomeEmail(e model.Created[models.User]) SendWelcomeEmail {
	return SendWelcomeEmail{User: e.Model}
}

func (j SendWelcomeEmail) Handle(ctx context.Context) error {
	return mail.To(j.User).Send(ctx, mails.Welcome{User: j.User})
}
