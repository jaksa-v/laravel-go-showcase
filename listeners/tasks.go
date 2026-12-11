package listeners

import (
	"context"

	"go.laravel.com/mail"
	"go.laravel.com/model"

	"app/actions"
	"app/events"
	"app/mails"
	"app/models"
)

func CelebrateFinishedProject(ctx context.Context, e events.TaskCompleted) error {
	project, err := model.Query[models.Project]().With("user").Find(ctx, e.ProjectID)
	if err != nil {
		return err
	}

	stillOpen, err := model.Related[models.Task](&project, "tasks").Scope(models.Open).Exists(ctx)
	if err != nil || stillOpen {
		return err
	}

	return mail.To(project.User).Queue(ctx, mails.ProjectFinished{Project: project})
}

func ForgetStatsWhenTaskCreated(ctx context.Context, e model.Created[models.Task]) error {
	return forgetStatsForProject(ctx, e.Model.ProjectID)
}

func ForgetStatsWhenTaskUpdated(ctx context.Context, e model.Updated[models.Task]) error {
	return forgetStatsForProject(ctx, e.Model.ProjectID)
}

func ForgetStatsWhenTaskDeleted(ctx context.Context, e model.Deleted[models.Task]) error {
	return forgetStatsForProject(ctx, e.Model.ProjectID)
}

func forgetStatsForProject(ctx context.Context, projectID int64) error {
	ownerID, err := model.Query[models.Project]().WhereEq("id", projectID).Value[int64](ctx, "user_id")
	if err != nil {
		return err
	}

	return actions.ForgetStats(ctx, ownerID)
}
