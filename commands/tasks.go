package commands

import (
	"context"
	"flag"
	"fmt"

	"go.laravel.com/console"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/models"
)

// OverdueTasks lists every open task past its due date.
type OverdueTasks struct {
	email string
}

func (*OverdueTasks) Name() string        { return "tasks:overdue" }
func (*OverdueTasks) Description() string { return "List open tasks that are past their due date" }

func (o *OverdueTasks) Flags(flags *flag.FlagSet) {
	flags.StringVar(&o.email, "user", "", "Only list tasks owned by the user with this `email`")
}

func (o *OverdueTasks) Run(ctx context.Context, c *console.Console) error {
	tasks, err := model.Query[models.Task]().
		Scope(models.Overdue(ctx)).
		When(o.email != "", func(q *model.Builder[models.Task]) *model.Builder[models.Task] {
			return q.WhereRelationEq("project.user", "email", o.email)
		}).
		With("project.user").
		OrderBy("due_on").
		OrderBy("id").
		Get(ctx)
	if err != nil {
		return err
	}

	if len(tasks) == 0 {
		c.Success("Nothing is overdue.")

		return nil
	}

	today := date.Today(ctx)
	rows := make([][]string, 0, len(tasks))

	for _, task := range tasks {
		days := task.DueOn.DaysUntil(today)
		rows = append(rows, []string{
			fmt.Sprint(task.ID),
			task.Title,
			task.Project.Name,
			task.Project.User.Email,
			c.Paint(console.Warning, fmt.Sprintf("%d %s late", days, str.Plural("day", days))),
		})
	}

	c.Table([]string{"ID", "Task", "Project", "Owner", "Due"}, rows)
	c.Warnf("%d overdue %s.", len(tasks), str.Plural("task", len(tasks)))

	return nil
}

// PruneTasks deletes tasks completed long ago.
type PruneTasks struct {
	days int
}

func (*PruneTasks) Name() string        { return "tasks:prune" }
func (*PruneTasks) Description() string { return "Delete tasks that were completed a while ago" }

func (p *PruneTasks) Flags(flags *flag.FlagSet) {
	flags.IntVar(&p.days, "days", 30, "Delete tasks completed more than this many `days` ago")
}

func (p *PruneTasks) Run(ctx context.Context, c *console.Console) error {
	cutoff := date.Now(ctx).AddDate(0, 0, -p.days)

	deleted, err := model.Query[models.Task]().WhereLt("completed_at", cutoff).Delete(ctx)
	if err != nil {
		return err
	}

	c.Successf("Pruned %d completed %s.", deleted, str.Plural("task", int(deleted)))

	return nil
}
