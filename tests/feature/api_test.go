package feature_test

import (
	"fmt"
	"testing"

	laravel "go.laravel.com"

	"app/apiauth"
	"app/database/factories"
	"app/tests"
)

func TestTheAPIReportsLaravelsVersion(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/version").AssertOK().AssertJSON(map[string]string{"laravel": laravel.Version})
}

func TestTheAPIRequiresAToken(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/api/projects").AssertUnauthorized()

}

func TestTheAPIListsProjectsForTheTokensOwner(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	client.Create(factories.Task.For("project", project))
	client.Create(factories.Project)

	token, err := apiauth.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).GetJSON("/api/projects").
		AssertOK().
		AssertJSONCount("data", 1).
		AssertJSONPath("data.0.open_tasks_count", 1).
		AssertJSONMissingPath("data.0.user")
}

func TestTasksCanBeCreatedThroughTheAPI(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	token, err := apiauth.Issue(client.Context(), &user)
	if err != nil {
		t.Fatal(err)
	}

	client.WithToken(token).PostJSON(fmt.Sprintf("/api/projects/%d/tasks", project.ID), map[string]any{"title": "From curl"}).
		AssertCreated().
		AssertJSONPath("title", "From curl").
		AssertJSONPath("priority", "medium")

	client.WithToken(token).PostJSON(fmt.Sprintf("/api/projects/%d/tasks", project.ID), map[string]any{}).
		AssertUnprocessable().
		AssertInvalid("title")
}
