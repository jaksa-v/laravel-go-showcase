package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Project struct {
	ID          int64      `json:"id"`
	UserID      int64      `json:"user_id"`
	Name        string     `json:"name"`
	Description *string    `json:"description"`
	ArchivedAt  *time.Time `json:"archived_at"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`

	User      *User  `json:"user,omitzero" model:"belongs_to"`
	Tasks     []Task `json:"tasks,omitzero" model:"has_many"`
	OpenTasks []Task `json:"open_tasks,omitzero" model:"has_many,scope=Open"`

	TasksCount     *int `json:"tasks_count,omitzero" model:"count"`
	OpenTasksCount *int `json:"open_tasks_count,omitzero" model:"count"`
}

func OwnedBy(user *User) func(*model.Builder[Project]) *model.Builder[Project] {
	return func(q *model.Builder[Project]) *model.Builder[Project] {
		return q.WhereEq("user_id", user.ID)
	}
}

func Active(q *model.Builder[Project]) *model.Builder[Project] {
	return q.WhereNull("archived_at")
}

// Another user's project answers 404 rather than 403, so its existence isn't revealed...
func ViewProject(project *Project) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		if user.ID != project.UserID {
			return auth.DenyAsNotFound()
		}

		return nil
	}
}

func UpdateProject(project *Project) auth.Ability[User] {
	return ViewProject(project)
}

func DeleteProject(project *Project) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if err := ViewProject(project)(ctx, user); err != nil {
			return err
		}

		if project.ArchivedAt == nil {
			return auth.Deny("Archive the project before deleting it.")
		}

		return nil
	}
}
