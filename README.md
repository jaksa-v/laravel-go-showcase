# Taskboard

A small project and task manager built to learn [Laravel for Go](https://laravel.com/go/docs). It puts
the framework's core features to work in one tested app, with a guide that explains where each one lives.

**New here? Start with [LEARNING.md](LEARNING.md).** It maps each concept to the file that shows it,
lists the differences from Laravel PHP, and ends with exercises.

## What it covers

- **HTTP:** resource and nested routes, middleware, typed form validation, rate limiting
- **Database:** migrations, models, relationships, scopes, eager loading, transactions, factories, seeders
- **Auth:** registration, login, policies, and a JSON API with bearer tokens
- **Background work:** events, listeners, queued jobs, emails, scheduled tasks, console commands
- **Frontend:** Inertia, React, TypeScript, and Tailwind, with flash messages and deferred props
- **Testing:** feature tests with fakes for mail, queues, and events, plus time travel

## Getting started

You'll need Go 1.27+ and Node 22.18+ or 24.11+. The app uses SQLite, so there's no database server to install.

```sh
git clone https://github.com/jaksa-v/laravel-go-showcase.git
cd laravel-go-showcase

cp .env.example .env
npm install
go run . key:generate
go run . migrate
go run . db:seed

npm run dev
```

Open http://localhost:8000 and log in as `test@example.com` with the password `password`.

`npm run dev` runs the Go server, a queue worker, and Vite, and reloads when you change the code. Emails
are written to its output instead of being sent.

## Useful commands

| Command | What it does |
| --- | --- |
| `go test ./...` | Run the tests |
| `go run . route:list` | List every route |
| `go run . tasks:overdue` | List overdue tasks |
| `go run . migrate:fresh` | Drop all tables and rebuild them (run `db:seed` again after) |
| `npm run check` | Check frontend formatting and linting |
| `npm run types:check` | Type-check the frontend |

With the Laravel CLI installed, you can write `laravel route:list` instead of `go run . route:list`.

## License

Released under the [MIT license](LICENSE.md). Scaffolded from the Laravel for Go application skeleton.
