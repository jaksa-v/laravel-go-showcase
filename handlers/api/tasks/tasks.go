package tasks

import (
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type NewTask struct {
	Title    string          `json:"title"`
	Priority models.Priority `json:"priority"`
	DueOn    *date.Date      `json:"due_on"`
}

func (f *NewTask) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Priority, rule.In(models.Priorities...)),
		rule.Field(&f.DueOn, rule.TodayOrAfter),
	)
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewTask]()
	if err != nil {
		return web.Fail(err)
	}

	task := models.Task{Title: form.Title, Priority: form.Priority, DueOn: form.DueOn}
	if err := model.CreateRelated(r, &project, "tasks", &task); err != nil {
		return web.Fail(err)
	}

	return web.Created(task)
}
