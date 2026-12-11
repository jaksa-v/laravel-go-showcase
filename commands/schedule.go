package commands

import (
	"context"

	"go.laravel.com/schedule"

	"app/jobs"
)

func Schedule(ctx context.Context, s *schedule.Schedule) {
	s.Job(jobs.SendOverdueReminders{}).DailyAt("08:00").OnOneRunner()

	s.Command("tasks:prune --days=90").Daily()

	s.Command("cache:prune").Hourly()
}
