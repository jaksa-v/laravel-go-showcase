package routes

import (
	"net/http"

	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/handlers/archivedprojects"
	"app/handlers/completedtasks"
	"app/handlers/dashboard"
	"app/handlers/mailpreviews"
	"app/handlers/projectreports"
	"app/handlers/projects"
	"app/handlers/registrations"
	"app/handlers/sessions"
	"app/handlers/tasks"
	"app/handlers/welcome"
)

func Web(route *routing.Router, cfg *config.Config) {
	route.Get("/", welcome.Show).Name("home")

	route.Middleware(auth.RedirectIfAuthenticated{}).Group(func(route *routing.Router) {
		route.Get("/register", registrations.Create).Name("register")
		route.Post("/register", registrations.Store)

		route.Get("/login", sessions.Create).Name("login")
		route.Post("/login", sessions.Store)
	})

	route.Middleware(auth.Authenticate{}).Group(func(route *routing.Router) {
		route.Post("/logout", sessions.Destroy).Name("logout")

		route.Get("/dashboard", dashboard.Show).Name("dashboard")

		route.Where("project", routing.Number).Resource("projects", routing.Resource{
			Index:   projects.Index,
			Create:  projects.Create,
			Store:   projects.Store,
			Show:    projects.Show,
			Edit:    projects.Edit,
			Update:  projects.Update,
			Destroy: projects.Destroy,
		})

		project := route.Prefix("/projects/{project}").Name("projects.").Where("project", routing.Number)
		project.Post("/archive", archivedprojects.Store).Name("archive.store")
		project.Delete("/archive", archivedprojects.Destroy).Name("archive.destroy")
		project.Post("/report", projectreports.Store).Name("report.store")
		project.Resource("tasks", routing.Resource{Store: tasks.Store})

		route.Where("task", routing.Number).Resource("tasks", routing.Resource{
			Edit:    tasks.Edit,
			Update:  tasks.Update,
			Destroy: tasks.Destroy,
		})

		task := route.Prefix("/tasks/{task}").Name("tasks.").Where("task", routing.Number)
		task.Post("/completion", completedtasks.Store).Name("completion.store")
		task.Delete("/completion", completedtasks.Destroy).Name("completion.destroy")

		route.Get("/settings/api-token", apitokens.Show).Name("api-token.show")
		route.Post("/settings/api-token", apitokens.Store).Name("api-token.store")
		route.Delete("/settings/api-token", apitokens.Destroy).Name("api-token.destroy")

		if cfg.App.Env == config.Local {
			route.Get("/mail-previews/welcome", mailpreviews.Welcome)
		}
	})

	route.Fallback(func(*web.Request) *web.Response {
		return web.Abort(http.StatusNotFound)
	})
}
