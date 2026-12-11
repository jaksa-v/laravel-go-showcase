package listeners

import laravel "go.laravel.com"

var All = []laravel.Listener{
	laravel.ListenQueued(QueueWelcomeEmail),

	laravel.Listen(CelebrateFinishedProject),

	laravel.Listen(ForgetStatsWhenTaskCreated),
	laravel.Listen(ForgetStatsWhenTaskUpdated),
	laravel.Listen(ForgetStatsWhenTaskDeleted),
}
