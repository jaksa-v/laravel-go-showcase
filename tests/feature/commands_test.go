package feature_test

import (
	"testing"
	"time"

	"go.laravel.com/date"

	"app/database/factories"
	"app/tests"
)

func TestTheOverdueCommandListsLateTasks(t *testing.T) {
	client := tests.New(t)
	late := client.Create(factories.Task.State(factories.DueOn(date.Today(client.Context()).AddDays(-4))))
	client.Create(factories.Task)

	client.Command("tasks:overdue").
		AssertSuccessful().
		AssertOutputContains(late.Title).
		AssertOutputContains("4 days late").
		AssertErrorOutputContains("1 overdue tasks.")
}

func TestThePruneCommandDeletesOldCompletedTasks(t *testing.T) {
	client := tests.New(t)
	old := client.Create(factories.Task.State(factories.CompletedTask))
	client.Travel(40 * 24 * time.Hour)
	recent := client.Create(factories.Task.State(factories.CompletedTask))

	client.Command("tasks:prune --days=30").AssertSuccessful().AssertErrorOutputContains("Pruned 1 completed tasks.")

	client.AssertModelMissing(&old)
	client.AssertModelExists(&recent)
}
