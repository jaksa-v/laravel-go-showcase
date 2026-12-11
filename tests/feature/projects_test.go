package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheProjectIndexListsOnlyYourActiveProjects(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	mine := client.Create(factories.Project.For("user", user))
	client.Create(factories.Project.For("user", user).State(factories.Archived))
	client.Create(factories.Project)

	client.ActingAs(&user).Get("/projects").
		AssertOK().
		AssertInertia("Projects/Index").
		AssertProp("projects.total", 1).
		AssertProp("projects.data.0.id", mine.ID)
}

func TestTheProjectIndexCanBeSearched(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Project.For("user", user), func(p *models.Project) { p.Name = "Garden makeover" })
	client.Create(factories.Project.For("user", user), func(p *models.Project) { p.Name = "Tax return" })

	client.ActingAs(&user).Get("/projects?search=garden").
		AssertProp("projects.total", 1).
		AssertProp("projects.data.0.name", "Garden makeover").
		AssertProp("filters.search", "garden")
}

func TestUsersCanCreateProjects(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/projects", url.Values{"name": {"Launch"}, "description": {""}}).
		AssertRedirectContains("/projects/")

	client.AssertDatabaseHas("projects", map[string]any{"user_id": user.ID, "name": "Launch", "description": nil})
}

func TestProjectsRequireAName(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/projects", url.Values{"name": {""}}).AssertInvalid("name")
}

func TestOtherUsersProjectsAreNotFound(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	theirs := client.Create(factories.Project)

	client.ActingAs(&user).Get(fmt.Sprintf("/projects/%d", theirs.ID)).AssertNotFound()
	client.ActingAs(&user).Put(fmt.Sprintf("/projects/%d", theirs.ID), url.Values{"name": {"Mine now"}}).AssertNotFound()
}

func TestTheProjectPageSplitsOpenAndCompletedTasks(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))
	open := client.Create(factories.Task.For("project", project))
	done := client.Create(factories.Task.For("project", project).State(factories.CompletedTask))

	client.ActingAs(&user).Get(fmt.Sprintf("/projects/%d", project.ID)).
		AssertOK().
		AssertInertia("Projects/Show").
		AssertProp("openTasks.0.id", open.ID).
		AssertProp("completedTasks.0.id", done.ID).
		AssertProp("can.delete", false)
}

func TestProjectsMustBeArchivedBeforeDeletion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	project := client.Create(factories.Project.For("user", user))

	client.ActingAs(&user).Delete(fmt.Sprintf("/projects/%d", project.ID)).AssertForbidden()
	client.AssertModelExists(&project)

	client.ActingAs(&user).Post(fmt.Sprintf("/projects/%d/archive", project.ID), nil).AssertRedirect("/")
	client.ActingAs(&user).Delete(fmt.Sprintf("/projects/%d", project.ID)).AssertRedirect("/projects")
	client.AssertModelMissing(&project)
}
