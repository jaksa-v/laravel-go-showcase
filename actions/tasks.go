package actions

import (
	"context"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/events"
	"app/models"
)

func CompleteTask(ctx context.Context, task *models.Task) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if err := model.Update(ctx, task, db.Values{"completed_at": date.Now(ctx)}); err != nil {
			return err
		}

		return event.Dispatch(ctx, events.TaskCompleted{TaskID: task.ID, ProjectID: task.ProjectID})
	})
}

func ReopenTask(ctx context.Context, task *models.Task) error {
	return model.Update(ctx, task, db.Values{"completed_at": nil})
}

func SyncTags(ctx context.Context, task *models.Task, names []string) error {
	ids := make([]int64, 0, len(names))

	for _, name := range names {
		tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return err
		}

		ids = append(ids, tag.ID)
	}

	_, err := model.Sync(ctx, task, "tags", ids)

	return err
}

func ParseTags(input string) []string {
	seen := map[string]bool{}
	tags := []string{}

	for name := range strings.SplitSeq(input, ",") {
		name = strings.ToLower(strings.TrimSpace(name))
		if name == "" || seen[name] {
			continue
		}

		seen[name] = true
		tags = append(tags, name)
	}

	return tags
}
