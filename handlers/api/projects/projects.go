package projects

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Index(r *web.Request) *web.Response {
	projects, err := model.Query[models.Project]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		Scope(models.Active).
		WithCount("open_tasks").
		OrderBy("name").
		OrderBy("id").
		Paginate(r, r.Page(25))
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(projects)
}

func Show(r *web.Request) *web.Response {
	project, err := model.Query[models.Project]().With("open_tasks.tags").FromRoute(r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	return web.JSON(project)
}
