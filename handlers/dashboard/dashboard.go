package dashboard

import (
	"context"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	stats, err := actions.Stats(r, user)
	if err != nil {
		return web.Fail(err)
	}

	projects, err := model.Query[models.Project]().
		Scope(models.OwnedBy(user)).
		Scope(models.Active).
		WithCount("tasks", "open_tasks").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Limit(6).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Dashboard", inertia.Props{
		"stats":    stats,
		"projects": projects,
		"overdue": inertia.Defer(func(ctx context.Context) ([]models.Task, error) {
			return actions.OverdueTasks(ctx, user)
		}),
	})
}
