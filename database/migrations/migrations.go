package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "0001_01_01_000000_create_users_table", Run: createUsersTable},
	{Name: "0001_01_01_000001_create_cache_table", Run: createCacheTable},
	{Name: "0001_01_01_000002_create_jobs_table", Run: createJobsTable},
	{Name: "2026_12_11_093050_create_projects_table", Run: createProjectsTable},
	{Name: "2026_12_11_093054_create_tasks_table", Run: createTasksTable},
	{Name: "2026_12_11_093057_create_tags_table", Run: createTagsTable},
	{Name: "2026_12_11_093101_add_api_token_to_users_table", Run: addApiTokenToUsersTable},
}
