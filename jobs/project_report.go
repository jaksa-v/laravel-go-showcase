package jobs

import (
	"context"
	"time"

	"go.laravel.com/mail"
	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/mails"
	"app/models"
)

type SendProjectReport struct {
	Project models.Project `queue:"model"`
}

func (SendProjectReport) JobOptions() queue.Options {
	return queue.Options{
		Tries:   3,
		Backoff: []time.Duration{10 * time.Second, time.Minute},
	}
}

func (j SendProjectReport) Handle(ctx context.Context) error {
	project := j.Project
	if err := model.Load(ctx, &project, "user"); err != nil {
		return err
	}

	open, err := model.Related[models.Task](&project, "tasks").
		Scope(models.Open).
		OrderBy("due_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	completed, err := model.Related[models.Task](&project, "tasks").Scope(models.Completed).Count(ctx)
	if err != nil {
		return err
	}

	overdue, err := model.Related[models.Task](&project, "tasks").Scope(models.Overdue(ctx)).Count(ctx)
	if err != nil {
		return err
	}

	report := mails.ProjectReport{Project: project, Open: open, Completed: completed, Overdue: overdue}

	return mail.To(project.User).Send(ctx, report)
}
