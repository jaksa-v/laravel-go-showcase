package routes

import (
	laravel "go.laravel.com"
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/apiauth"
	"app/handlers/api/projects"
	"app/handlers/api/tasks"
)

func API(route *routing.Router, cfg *config.Config) {
	route.Get("/version", version)

	route.Middleware(auth.Via(apiauth.User), middleware.ThrottlePerMinute(60)).Group(func(route *routing.Router) {
		route.Get("/projects", projects.Index)
		route.Get("/projects/{project}", projects.Show).Where("project", routing.Number)
		route.Post("/projects/{project}/tasks", tasks.Store).Where("project", routing.Number)
	})
}

func version(*web.Request) *web.Response {
	return web.JSON(map[string]string{"laravel": laravel.Version})
}
