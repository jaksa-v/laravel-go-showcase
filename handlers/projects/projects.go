package projects

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
	"app/services"
)

type ProjectForm struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
}

func (f *ProjectForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(100)),
		rule.Field(&f.Description, rule.Max(2000)),
	)
}

type Filters struct {
	Search   string `json:"search"`
	Archived bool   `json:"archived"`
}

func Index(r *web.Request) *web.Response {
	filters, err := r.Query[Filters]()
	if err != nil {
		return web.Fail(err)
	}

	projects, err := model.Query[models.Project]().
		Scope(models.OwnedBy(models.CurrentUser(r))).
		When(filters.Search != "", func(q *model.Builder[models.Project]) *model.Builder[models.Project] {
			return q.WhereLike("name", "%"+filters.Search+"%", false)
		}).
		When(filters.Archived, func(q *model.Builder[models.Project]) *model.Builder[models.Project] {
			return q.WhereNotNull("archived_at")
		}).
		When(!filters.Archived, models.Active).
		WithCount("tasks", "open_tasks").
		OrderByDesc("updated_at").
		OrderByDesc("id").
		Paginate(r, r.Page(services.From(r).ProjectsPerPage))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Index", inertia.Props{
		"projects": projects.WithQueryString(),
		"filters":  filters,
	})
}

func Create(r *web.Request) *web.Response {
	return inertia.Render("Projects/Create")
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[ProjectForm]()
	if err != nil {
		return web.Fail(err)
	}

	project := models.Project{
		UserID:      models.CurrentUser(r).ID,
		Name:        form.Name,
		Description: form.Description,
	}
	if err := model.Create(r, &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project created.")

	return web.RedirectRoute("projects.show", "project", &project)
}

func Show(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ViewProject(&project)); err != nil {
		return web.Fail(err)
	}

	open, err := model.Related[models.Task](&project, "tasks").
		Scope(models.Open).
		With("tags").
		InOrderOf("priority", models.High, models.Medium, models.Low).
		OrderBy("due_on").
		OrderBy("id").
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	completed, err := model.Related[models.Task](&project, "tasks").
		Scope(models.Completed).
		With("tags").
		OrderByDesc("completed_at").
		OrderByDesc("id").
		Limit(20).
		Get(r)
	if err != nil {
		return web.Fail(err)
	}

	canDelete, err := auth.Can(r, models.DeleteProject(&project))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Show", inertia.Props{
		"project":        project,
		"openTasks":      open,
		"completedTasks": completed,
		"priorities":     models.Priorities,
		"can":            map[string]bool{"delete": canDelete},
	})
}

func Edit(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Projects/Edit", inertia.Props{"project": project})
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[ProjectForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &project, db.Values{"name": form.Name, "description": form.Description}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project updated.")

	return web.RedirectRoute("projects.show", "project", &project)
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteProject(&project)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &project); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Project deleted.")

	return web.RedirectRoute("projects.index")
}
