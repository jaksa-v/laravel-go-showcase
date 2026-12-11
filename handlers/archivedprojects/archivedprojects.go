package archivedprojects

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Store(r *web.Request) *web.Response {
	return setArchivedAt(r, date.Now(r), "Project archived.")
}

func Destroy(r *web.Request) *web.Response {
	return setArchivedAt(r, nil, "Project restored.")
}

func setArchivedAt(r *web.Request, archivedAt any, toast string) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &project, db.Values{"archived_at": archivedAt}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", toast)

	return web.Back()
}
