package tasks

import (
	"context"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type TaskForm struct {
	Title    string          `json:"title"`
	Notes    *string         `json:"notes"`
	Priority models.Priority `json:"priority"`
	DueOn    *date.Date      `json:"due_on"`
	Tags     string          `json:"tags"`

	creating bool
}

func (f *TaskForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Max(255)),
		rule.Field(&f.Notes, rule.Max(5000)),
		rule.Field(&f.Priority, rule.Required, rule.In(models.Priorities...)),
		rule.Field(&f.DueOn, rule.When(f.creating, rule.TodayOrAfter)).Label("due date"),
		rule.Field(&f.Tags, tagList),
	)
}

var tagList = rule.Func(func(ctx context.Context, field validation.Field) error {
	tags := actions.ParseTags(field.String())

	if len(tags) > 5 {
		return field.Fail("Add at most 5 :attribute.")
	}

	for _, tag := range tags {
		if len([]rune(tag)) > 30 {
			return field.Fail("Each of the :attribute must be at most 30 characters.")
		}
	}

	return nil
})

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateProject(&project)); err != nil {
		return web.Fail(err)
	}

	form := TaskForm{creating: true}
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		task := models.Task{Title: form.Title, Notes: form.Notes, Priority: form.Priority, DueOn: form.DueOn}
		if err := model.CreateRelated(ctx, &project, "tasks", &task); err != nil {
			return err
		}

		return actions.SyncTags(ctx, &task, actions.ParseTags(form.Tags))
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task added.")

	return web.Back()
}

func Edit(r *web.Request) *web.Response {
	task, err := model.Query[models.Task]().With("project", "tags").FromRoute(r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageTask(&task)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Tasks/Edit", inertia.Props{
		"task":       task,
		"tags":       tagNames(task.Tags),
		"priorities": models.Priorities,
	})
}

func Update(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageTask(&task)); err != nil {
		return web.Fail(err)
	}

	var form TaskForm
	if err := r.ValidateInto(&form); err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		err := model.Update(ctx, &task, db.Values{
			"title":    form.Title,
			"notes":    form.Notes,
			"priority": form.Priority,
			"due_on":   form.DueOn,
		})
		if err != nil {
			return err
		}

		return actions.SyncTags(ctx, &task, actions.ParseTags(form.Tags))
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task updated.")

	return web.RedirectRoute("projects.show", "project", task.ProjectID)
}

func Destroy(r *web.Request) *web.Response {
	task, err := model.FromRoute[models.Task](r, "task")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageTask(&task)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &task); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Task deleted.")

	return web.Back()
}

func tagNames(tags []models.Tag) string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}

	return strings.Join(names, ", ")
}
