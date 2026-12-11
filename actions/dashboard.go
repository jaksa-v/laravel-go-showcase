package actions

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/cache"
	"go.laravel.com/date"
	"go.laravel.com/model"

	"app/models"
)

type DashboardStats struct {
	OpenTasks         int `json:"open_tasks"`
	OverdueTasks      int `json:"overdue_tasks"`
	HighPriority      int `json:"high_priority"`
	CompletedThisWeek int `json:"completed_this_week"`
}

func Stats(ctx context.Context, user *models.User) (DashboardStats, error) {
	return cache.Remember(ctx, statsKey(user.ID), 10*time.Minute, func(ctx context.Context) (DashboardStats, error) {
		var stats DashboardStats
		var err error

		if stats.OpenTasks, err = tasksOf(user).Scope(models.Open).Count(ctx); err != nil {
			return stats, err
		}
		if stats.OverdueTasks, err = tasksOf(user).Scope(models.Overdue(ctx)).Count(ctx); err != nil {
			return stats, err
		}
		if stats.HighPriority, err = tasksOf(user).Scope(models.Open).WhereEq("priority", models.High).Count(ctx); err != nil {
			return stats, err
		}

		weekAgo := date.Now(ctx).AddDate(0, 0, -7)
		stats.CompletedThisWeek, err = tasksOf(user).WhereGe("completed_at", weekAgo).Count(ctx)

		return stats, err
	})
}

func ForgetStats(ctx context.Context, userID int64) error {
	return cache.Forget(ctx, statsKey(userID))
}

func OverdueTasks(ctx context.Context, user *models.User) ([]models.Task, error) {
	return tasksOf(user).
		Scope(models.Overdue(ctx)).
		With("project").
		OrderBy("due_on").
		OrderBy("id").
		Get(ctx)
}

func tasksOf(user *models.User) *model.Builder[models.Task] {
	return model.Query[models.Task]().WhereRelationEq("project", "user_id", user.ID)
}

func statsKey(userID int64) string {
	return fmt.Sprintf("dashboard:stats:%d", userID)
}
