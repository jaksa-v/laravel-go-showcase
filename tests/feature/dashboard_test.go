package feature_test

import (
	"testing"

	"go.laravel.com/date"

	"app/actions"
	"app/database/factories"
	"app/tests"
)

func TestTheDashboardShowsTaskStats(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	yesterday := date.Today(client.Context()).AddDays(-1)
	client.Create(factories.Task.For("project", project).State(factories.DueOn(yesterday)))
	client.Create(factories.Task.For("project", project).State(factories.CompletedTask))
	client.Create(factories.Task)

	client.ActingAs(&user).Get("/dashboard").
		AssertOK().
		AssertInertia("Dashboard").
		AssertProp("stats.open_tasks", 1).
		AssertProp("stats.overdue_tasks", 1).
		AssertProp("stats.completed_this_week", 1).
		AssertProp("projects.0.open_tasks_count", 1)
}

func TestCachedStatsAreForgottenWhenTasksChange(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))

	before, err := actions.Stats(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	client.Create(factories.Task.For("project", project))

	after, err := actions.Stats(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	if before.OpenTasks != 0 || after.OpenTasks != 1 {
		t.Errorf("open tasks went from %d to %d, want 0 to 1", before.OpenTasks, after.OpenTasks)
	}
}
