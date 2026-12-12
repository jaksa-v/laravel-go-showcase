# Learning Laravel for Go with Taskboard

Taskboard is a small project and task manager. It was scaffolded with `laravel new --go` and then
grown into an app that uses most of the framework features you'll need day to day. Every feature
lives in a real, tested code path, so you can read it, change it, and watch the tests react.

The framework's own docs ship inside the Go module, matched to the exact version this app uses:

```sh
.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh   # → ~/go/pkg/mod/go.laravel.com@v0.3.0/docs
```

Read those docs alongside this guide. The online docs live at https://laravel.com/go/docs.

---

## 1. Running it

**Prerequisites:** Go 1.27+, and Node 22.18+ or 24.11+ for the frontend. Herd installs Node under
`~/Library/Application Support/Herd/config/nvm`, but doesn't put it on your `PATH`. Either
`brew install node`, or add Herd's copy to your shell profile:

```sh
export PATH="$HOME/Library/Application Support/Herd/config/nvm/versions/node/v24.24.0/bin:$PATH"
```

Then:

```sh
cp .env.example .env              # first time only
npm install                       # first time only
laravel key:generate              # first time only
laravel migrate:fresh             # SQLite file at storage/database.sqlite
laravel db:seed                   # test@example.com / password, plus sample projects
npm run dev                       # Go server (hot reload via air) + queue worker + Vite
```

Open http://localhost:8000 and log in as `test@example.com` / `password`.

| Command | What it does |
| --- | --- |
| `go test ./...` | Runs the feature tests (each test gets an isolated, rolled-back database) |
| `laravel route:list` | Every route, its name and handler |
| `laravel tasks:overdue` | Custom command: a table of overdue tasks (`--user=email` to filter) |
| `laravel tasks:prune --days=30` | Custom command: deletes old completed tasks |
| `laravel schedule:list` | The schedule from `commands/schedule.go` |
| `laravel queue:work` | Processes queued jobs and mail (`npm run dev` already runs one) |
| `laravel list` | Every built-in and custom command |

`laravel` is the CLI from Herd. Inside a project, `laravel <cmd>` is the same as `go run . <cmd>`.
Mail uses the `log` mailer, so sent emails show up in the server/worker output.

---

## 2. The big picture

There's no auto-discovery and no service container magic. `main.go` calls
`laravel.Run(bootstrap.Options())`, and **[bootstrap/app.go](bootstrap/app.go)** lists everything
the app has: routes, middleware, DB drivers, migrations, seeders, commands, the schedule, listeners,
jobs and services. If something isn't listed there, or in one of the `All` slices it points to, it
doesn't exist. A listener you forget to register **fails silently**.

```
request → global middleware → web/api middleware groups → route middleware → handler(r) → *web.Response
```

A handler is just `func(r *web.Request) *web.Response`. `r` is also a `context.Context`, and that
context carries everything: the DB (and the current transaction), the logged-in user, config, cache,
fakes in tests. That's why almost every framework function takes `ctx` first.

---

## 3. Guided tour: concept → where to look

Work through these roughly in order. Each row points at the file to read and the test that proves it.

### Routing & handlers
| Concept | Where | Notes |
| --- | --- | --- |
| Route files, groups, names | [routes/web.go](routes/web.go) | `route.Middleware(...).Group(...)`, `.Name("login")` |
| Resource routes | `route.Resource("projects", routing.Resource{...})` | 7 CRUD actions → `handlers/projects` |
| Nested & prefixed routes | `route.Prefix("/projects/{project}").Name("projects.")` | `projects.tasks.store` |
| Constraining params | `.Where("project", routing.Number)` | `/projects/abc` → 404 before your code runs |
| **Sub-resources instead of custom verbs** | [handlers/completedtasks](handlers/completedtasks/completedtasks.go), [handlers/archivedprojects](handlers/archivedprojects/archivedprojects.go) | "complete a task" = `POST /tasks/{task}/completion`; "reopen" = `DELETE` |
| Environment-only routes | the `/mail-previews/welcome` route | only registered when `APP_ENV=local` |
| Stateless API routes | [routes/api.go](routes/api.go) | auto-prefixed with `/api`, no sessions/CSRF |

### Requests, validation & responses
| Concept | Where |
| --- | --- |
| Typed form structs + `Rules()` | `ProjectForm` in [handlers/projects](handlers/projects/projects.go) |
| `r.Validate[T]()` → `web.Fail(err)` | redirects back with errors for web/Inertia, `422` JSON for API clients |
| Query-string structs | `Filters` + `r.Query[Filters]()` in `projects.Index` |
| Input transforms | `transform:"lowercase"` on emails in [handlers/registrations](handlers/registrations/registrations.go) |
| DB rules | `model.Unique[models.User]()` in registration |
| Conditional rules | `rule.When(f.creating, rule.TodayOrAfter)` in [handlers/tasks](handlers/tasks/tasks.go) |
| Custom inline rule | `tagList = rule.Func(...)` in [handlers/tasks](handlers/tasks/tasks.go) |
| Unexported state on forms | `TaskForm.creating` + `r.ValidateInto(&form)` |
| Calendar dates | `*date.Date` for `due_on` (no time zone surprises) |
| Responses | `inertia.Render`, `web.RedirectRoute`, `web.Back`, `web.JSON`, `web.Created`, `web.Abort` |

### Database: migrations, models, queries
| Concept | Where |
| --- | --- |
| Generating migrations | `laravel make:migration create_x_table` (it also registers it in [migrations.go](database/migrations/migrations.go)) |
| Schema builder | [create_tasks_table](database/migrations/2026_12_11_093054_create_tasks_table.go): `ForeignID().Constrained().CascadeOnDelete()`, `Enum`, `Date`, indexes |
| Altering a table | [add_api_token_to_users_table](database/migrations/2026_12_11_093101_add_api_token_to_users_table.go) (`schema.Alter`). Migrations are **forward-only**: no `down()` |
| Models are plain structs | [models/task.go](models/task.go): `json` tags, pointers for nullable columns, `db:",default"` |
| String enums | `type Priority string` + constants, validated with `rule.In(models.Priorities...)` |
| Relationships | `belongs_to`, `has_many`, `belongs_to_many,table=tag_task` struct tags |
| Filtered relationship | `OpenTasks []Task \`model:"has_many,scope=Open"\`` on [Project](models/project.go) |
| Relationship counts | `TasksCount *int \`model:"count"\`` + `.WithCount("tasks", "open_tasks")` |
| Scopes | `models.Active`, `models.OwnedBy(user)`, `models.Overdue(ctx)` → `.Scope(...)` |
| Conditional queries | `.When(cond, func(q) q)` in `projects.Index` |
| Querying through relations | `WhereRelationEq("project", "user_id", id)` in [actions/dashboard.go](actions/dashboard.go); nested `"project.user"` in the overdue command |
| Eager loading | `.With("project.user")`, `.With("tags")`. **Nothing is ever lazy-loaded** |
| Related queries | `model.Related[models.Task](&project, "tasks")` |
| Creating through a relation | `model.CreateRelated(ctx, &project, "tasks", &task)` |
| Many-to-many sync | `model.FirstOrCreate` + `model.Sync` in [actions/tasks.go](actions/tasks.go) |
| Transactions | `db.Transaction(ctx, func(ctx) error {...})`. Pass the *inner* ctx! |
| Pagination | `.Paginate(r, r.Page(n))` + `.WithQueryString()`, rendered by [Pagination.tsx](resources/js/components/Pagination.tsx) |
| Model hooks | `Task.Creating` defaults the priority |
| Factories & states | [database/factories](database/factories/), `.For("user", user)`, `.State(factories.Archived)`, `.Attach("tags", ...)` |
| Seeders | [database/seeders/seeders.go](database/seeders/seeders.go) (`WithoutEvents: true` mutes model events) |

### Auth & authorization
| Concept | Where |
| --- | --- |
| Session guard | `auth.Session[models.User]{}` in [bootstrap/app.go](bootstrap/app.go) |
| Register / login / logout | [handlers/registrations](handlers/registrations/registrations.go), [handlers/sessions](handlers/sessions/sessions.go) |
| Login throttling | `rate.Check` / `rate.Hit` / `rate.Clear` in `sessions.Store` |
| Guest-only / auth-only groups | `auth.RedirectIfAuthenticated{}` and `auth.Authenticate{}` in [routes/web.go](routes/web.go) |
| Current user | `models.CurrentUser(r)` |
| Policies are just functions | `ViewProject`, `DeleteProject` in [models/project.go](models/project.go); `ManageTask` in [models/task.go](models/task.go) |
| 404 instead of 403 | `auth.DenyAsNotFound()` so other users' records stay invisible |
| Denial with a reason | `auth.Deny("Archive the project before deleting it.")` |
| Checking without failing | `auth.Can(r, ...)` → `can.delete` prop for the UI |
| Bearer-token API auth | [apiauth/apiauth.go](apiauth/apiauth.go) + `auth.Via(apiauth.User)`. Tokens stored as SHA-256 |

### Background work
| Concept | Where |
| --- | --- |
| Domain events | [events/tasks.go](events/tasks.go): `TaskCompleted`, dispatched in [actions/tasks.go](actions/tasks.go) |
| Listeners (must be registered!) | [listeners/listeners.go](listeners/listeners.go) |
| Model events | `model.Created[models.Task]` etc. → forget cached dashboard stats ([listeners/tasks.go](listeners/tasks.go)) |
| Queued listener | `laravel.ListenQueued(QueueWelcomeEmail)` sends the welcome mail off-request ([listeners/users.go](listeners/users.go)) |
| Queued jobs | [jobs/project_report.go](jobs/project_report.go): `queue:"model"` re-fetches fresh data on the worker; `JobOptions` sets retries/backoff |
| Dispatching | `queue.Dispatch(r, jobs.SendProjectReport{...})` in [handlers/projectreports](handlers/projectreports/projectreports.go) |
| Mailables & views | [mails/mails.go](mails/mails.go) + [resources/views/mails](resources/views/mails/) (Go templates, `mail::layout`, `mail::button`, `mail::table`) |
| View helpers | `ViewFuncs` in [bootstrap/app.go](bootstrap/app.go) gives mail views `plural` (`str.Plural`) |
| Send vs queue mail | `mail.To(u).Send(...)` vs `.Queue(...)` |
| Scheduler | [commands/schedule.go](commands/schedule.go): a job daily at 08:00 on one runner, commands daily/hourly |
| Console commands | [commands/tasks.go](commands/tasks.go): flags, `c.Table`, `c.Paint`, `c.Successf` |

### Cross-cutting
| Concept | Where |
| --- | --- |
| Cache | `cache.Remember` / `cache.Forget` in [actions/dashboard.go](actions/dashboard.go) |
| Services (DI the Go way) | [services/services.go](services/services.go): built once from env, read with `services.From(r)` |
| Custom middleware | [metrics/timing.go](metrics/timing.go): adds `Server-Timing`, registered globally in debug |
| Rate-limit middleware | `middleware.ThrottlePerMinute(60)` on the API group |
| Time | always `date.Now(ctx)` / `date.Today(ctx)`, never `time.Now()`, so tests can time-travel |
| Actions | [actions/](actions/): reusable domain functions shared by handlers, jobs and listeners |

### Frontend (Inertia + React + TypeScript + Tailwind v4)
| Concept | Where |
| --- | --- |
| Page = component name | `inertia.Render("Projects/Show", ...)` → [pages/Projects/Show.tsx](resources/js/pages/Projects/Show.tsx) |
| Shared props | `share()` in [bootstrap/app.go](bootstrap/app.go) adds `auth.user` and `name`; typed in [types/index.ts](resources/js/types/index.ts) |
| Flash messages | `inertia.Flash(r, "toast", ...)` → `usePage().flash.toast` in [AppLayout](resources/js/layouts/AppLayout.tsx) |
| Show-once secrets | API token flashed once → [Settings/ApiToken.tsx](resources/js/pages/Settings/ApiToken.tsx) |
| Forms | `<Form action method>` render-prop gives `errors` / `processing` |
| Non-GET links | `<Link method="post" as="button">` for complete/archive/logout |
| Deferred props | `inertia.Defer(...)` + `<Deferred data="overdue">` on the [Dashboard](resources/js/pages/Dashboard.tsx) |
| Prefetching | `<Link prefetch>` in the nav. [app.tsx](resources/js/app.tsx) clears prefetched pages after every change, so they never show old data |

### Testing
Everything above has a test in [tests/feature](tests/feature/). Patterns worth stealing:

- HTTP feature tests: `client.ActingAs(&user).Post(...).AssertRedirect(...)`, `AssertInertia` + `AssertProp`
- Validation: `AssertInvalid("name")`, `AssertInvalidMessage("tags", "at most 5")`
- Authorization: `AssertNotFound()` for other users' records, `AssertForbidden()` for policy denials
- DB: `AssertDatabaseHas`, `AssertModelMissing`, `model.Refresh(client.Context(), &task)`
- Fakes: `mailtest.New`, `queuetest.New`, `eventtest.New(client, eventtest.Only(...))`
- Jobs directly: `client.Attempt(jobs.SendOverdueReminders{}).AssertSucceeded()`
- Listeners directly: call the function with `client.Context()`
- Commands: `client.Command("tasks:overdue").AssertOutputContains(...)`
- Time travel: `client.Travel(40 * 24 * time.Hour)` in the prune test

---

## 4. Coming from Laravel PHP: what's different

- **Explicit wiring.** No auto-discovery of listeners, commands, jobs or policies. Register them, or nothing happens.
- **Context everywhere.** `ctx` (or `r`) is how code finds the DB, transaction, user and config. In tests, always use `client.Context()`.
- **No lazy loading.** `project.Tasks` is empty unless you `.With("tasks")` or `model.Load(...)`.
- **No mass assignment.** Validate into a form struct, then copy fields into the model yourself.
- **Typed input only.** There's no `$request->input('x')`. Body → `r.Validate[T]`, query → `r.Query[T]`, and the two never mix.
- **Policies are functions** returning `auth.Ability[User]` closures, not classes.
- **Forward-only migrations.** During local development, edit and `migrate:fresh`. After shipping, add a new migration.
- **Errors are values.** Handlers end with `return web.Fail(err)`, and lower layers return wrapped errors.
- **Compile-time safety nets.** `validation.For(f, rule.Field(&f.Title, ...))` won't compile for a misspelled field, and the query builder panics with the list of valid columns.
- **One binary.** Views are embedded with `//go:embed`. `go build` gives you a single deployable `app` file.

> Tip: when the docs and the compiler disagree, trust the compiler and the source in
> `~/go/pkg/mod/go.laravel.com@v0.3.0`. For example, the auth guide shows `_, _ = rate.Hit(...)`,
> but `rate.Hit` actually returns only an `error`.

---

## 5. Exercises

1. **Comments on tasks.** Add a `comments` table, a `Comment` model (`belongs_to` task and user), a nested
   `handlers/taskcomments` package with `Store`/`Destroy`, and tests. Use `model.CreateRelated`.
2. **Project slugs.** Give projects a `slug` column filled in a `Creating` hook, add `RouteKeyName()`, and
   make URLs read `/projects/garden-makeover`.
3. **Soft deletes.** Read `docs/models.md` and replace the archive flow with soft deletes.
4. **A notification.** Read `docs/notifications.md` and turn the overdue email into a notification.
5. **A workflow.** Read `docs/workflows.md` and write an onboarding workflow: welcome mail, wait 2 days, then send a tips email.
6. **Broadcasting.** Read `docs/broadcasting.md` and push a `TaskCompleted` event to the project page in real time.
7. **Feature flag.** Gate the API token page behind a flag (`docs/feature-flags.md`) and test both states.
8. **Switch to Postgres.** Swap `sqlite.Driver` for `postgres.Driver` in `bootstrap/app.go`, set `DATABASE_URL`, and run the tests.
