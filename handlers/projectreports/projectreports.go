package projectreports

import (
	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/jobs"
	"app/models"
)

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.SendProjectReport{Project: project}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Report queued — check your inbox (or the log) shortly.")

	return web.Back()
}
