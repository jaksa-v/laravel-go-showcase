package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/model"
)

type Priority string

const (
	Low    Priority = "low"
	Medium Priority = "medium"
	High   Priority = "high"
)

var Priorities = []Priority{Low, Medium, High}

type Task struct {
	ID          int64      `json:"id"`
	ProjectID   int64      `json:"project_id"`
	Title       string     `json:"title"`
	Notes       *string    `json:"notes"`
	Priority    Priority   `json:"priority" db:",default"`
	DueOn       *date.Date `json:"due_on"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	Project *Project `json:"project,omitzero" model:"belongs_to"`
	Tags    []Tag    `json:"tags,omitzero" model:"belongs_to_many,table=tag_task"`
}

// Project's `has_many,scope=Open` relationship looks the scope up as a method on Task...
func (Task) Open(q *model.Builder[Task]) *model.Builder[Task] {
	return Open(q)
}

func Open(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNull("completed_at")
}

func Completed(q *model.Builder[Task]) *model.Builder[Task] {
	return q.WhereNotNull("completed_at")
}

func Overdue(ctx context.Context) func(*model.Builder[Task]) *model.Builder[Task] {
	return func(q *model.Builder[Task]) *model.Builder[Task] {
		return q.Scope(Open).WhereLt("due_on", date.Today(ctx))
	}
}

func (t *Task) IsCompleted() bool {
	return t.CompletedAt != nil
}

func (t *Task) Creating(ctx context.Context) error {
	if t.Priority == "" {
		t.Priority = Medium
	}

	return nil
}

// Tasks don't store an owner, so the ability asks the database who owns the task's project...
func ManageTask(task *Task) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		ownerID, err := model.Query[Project]().WhereEq("id", task.ProjectID).Value[int64](ctx, "user_id")
		if err != nil {
			return err
		}

		if ownerID != user.ID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}
