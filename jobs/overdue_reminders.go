package jobs

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/mails"
	"app/models"
)

type SendOverdueReminders struct{}

func (SendOverdueReminders) Handle(ctx context.Context) error {
	tasks, err := model.Query[models.Task]().
		Scope(models.Overdue(ctx)).
		With("project.user").
		OrderBy("due_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	for _, owned := range groupByOwner(tasks) {
		owner := owned[0].Project.User

		if err := mail.To(owner).Queue(ctx, mails.OverdueReminder{User: *owner, Tasks: owned}); err != nil {
			return err
		}
	}

	return nil
}

func groupByOwner(tasks []models.Task) [][]models.Task {
	index := map[int64]int{}
	groups := [][]models.Task{}

	for _, task := range tasks {
		ownerID := task.Project.UserID

		i, ok := index[ownerID]
		if !ok {
			i = len(groups)
			index[ownerID] = i
			groups = append(groups, nil)
		}

		groups[i] = append(groups[i], task)
	}

	return groups
}
