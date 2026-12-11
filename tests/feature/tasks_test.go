package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/date"
	"go.laravel.com/eventtest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/events"
	"app/models"
	"app/tests"
)

func TestUsersCanAddTasksWithTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))

	client.ActingAs(&user).Post(fmt.Sprintf("/projects/%d/tasks", project.ID), url.Values{
		"title":    {"Write the launch post"},
		"priority": {"high"},
		"due_on":   {date.Today(client.Context()).AddDays(3).String()},
		"tags":     {"Marketing, blog, marketing"},
	}).AssertValid()

	task, err := model.Query[models.Task]().With("tags").WhereEq("project_id", project.ID).Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if task.Priority != models.High || len(task.Tags) != 2 {
		t.Errorf("got priority %q and %d tags, want high and 2 tags", task.Priority, len(task.Tags))
	}
}

func TestNewTasksCannotBeDueInThePast(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))

	client.ActingAs(&user).Post(fmt.Sprintf("/projects/%d/tasks", project.ID), url.Values{
		"title":    {"Too late"},
		"priority": {"urgent"},
		"due_on":   {date.Today(client.Context()).AddDays(-1).String()},
		"tags":     {"a,b,c,d,e,f"},
	}).AssertInvalid("priority", "due_on", "tags").AssertInvalidMessage("tags", "at most 5")
}

func TestCompletingATaskDispatchesAnEvent(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	task := client.Create(factories.Task.For("project", project))
	dispatched := eventtest.New(client, eventtest.Only(events.TaskCompleted{}))

	client.ActingAs(&user).Post(fmt.Sprintf("/tasks/%d/completion", task.ID), nil).AssertRedirect("/")

	dispatched.AssertDispatched(func(e events.TaskCompleted) bool {
		return e.TaskID == task.ID && e.ProjectID == project.ID
	})

	if err := model.Refresh(client.Context(), &task); err != nil {
		t.Fatal(err)
	}
	if !task.IsCompleted() {
		t.Error("expected the task to be completed")
	}
}

func TestTasksCanBeReopened(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	task := client.Create(factories.Task.For("project", project).State(factories.CompletedTask))

	client.ActingAs(&user).Delete(fmt.Sprintf("/tasks/%d/completion", task.ID)).AssertRedirect("/")

	client.AssertDatabaseHas("tasks", map[string]any{"id": task.ID, "completed_at": nil})
}

func TestUsersCannotTouchOtherUsersTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Task)

	client.ActingAs(&user).Post(fmt.Sprintf("/tasks/%d/completion", theirs.ID), nil).AssertNotFound()
	client.ActingAs(&user).Delete(fmt.Sprintf("/tasks/%d", theirs.ID)).AssertNotFound()
	client.AssertModelExists(&theirs)
}

func TestTasksCanBeUpdated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	overdue := date.Today(client.Context()).AddDays(-2)
	task := client.Create(factories.Task.For("project", project).State(factories.DueOn(overdue)))

	client.ActingAs(&user).Put(fmt.Sprintf("/tasks/%d", task.ID), url.Values{
		"title":    {"Renamed"},
		"priority": {"low"},
		"due_on":   {overdue.String()},
		"tags":     {""},
	}).AssertRedirect(fmt.Sprintf("/projects/%d", project.ID))

	client.AssertDatabaseHas("tasks", map[string]any{"id": task.ID, "title": "Renamed", "priority": "low"})
}
