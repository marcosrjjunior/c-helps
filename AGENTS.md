# Laravel for Go Application

c-helps is a Q&A app (questions, answers, tags, votes) with GitHub sign-in. It's a full-stack Laravel for Go application with an Inertia + React + TypeScript + Tailwind frontend, using unstyled UI SDK (`@ui-sdk/react`) components, and Bun for frontend tooling.

## Project Layout

- `bootstrap/app.go` — Application options (`bootstrap.Options()`): routes, middleware, database driver, migrations, and seeders.
- `routes/web.go` — Route definitions.
- `handlers/` — Request handler packages organized by resource.
- `actions/` — Multi-step domain operations shared by handlers (tag syncing, voting).
- `models/` — Database models with their authorization policies (and `CurrentUser`).
- `notifications/` — Notifications (the Slack announcement for new questions).
- `services/` — Settings read from the environment (`SLACK_WEBHOOK_URL`), accessed via `services.From(ctx)`.
- `database/` — Migrations, seeders, and factories.
- `resources/js/pages/` — Inertia React page components; shared pieces live in `components/`, `layouts/`, `lib/`, and `types/`.
- `tests/feature/` — Feature tests using `tests.New(t)`.

New questions are announced to Slack in the background (`r.Background` in `questions.Store`, no queue) when `SLACK_WEBHOOK_URL` is set; the app works normally without it. The app has no API routes, console commands, queued jobs, or events. Add the matching package and wire it into `bootstrap/app.go` if a feature needs one.

## Commands

- Run tests: `go test ./...` (filter by name, e.g. `go test ./tests/feature -run Posts`)
- Run app commands: `laravel <command>` (e.g. `laravel route:list`, `laravel list`, `laravel migrate`), or `go run . <command>` if the `laravel` CLI is not installed
- Vet Go: `go vet ./...`
- Format Go: `gofmt -w .`
- Typecheck frontend: `bun run types:check`
- Lint/format frontend: `bun run check` / `bun run check:fix`
- Build frontend assets: `bun run build`

## Conventions

- Check the installed framework docs first. Never guess Laravel for Go APIs from Laravel PHP or other Go frameworks—use the `writing-laravel-go-apps` skill to locate and read the exact Markdown docs for the installed `go.laravel.com` version.
- Check sibling files before adding new code and match the application's existing patterns. Be disciplined about creating new folders—organize cleanly by domain, keep a model's authorization policy alongside the model (or in `policies/` if the project uses one), and group small sets of events or listeners together rather than splitting every type into its own file.
- Keep handlers lean and resource-oriented, using standard CRUD actions (`Index`, `Show`, `Create`, `Store`, `Edit`, `Update`, `Destroy`). When an operation doesn't fit those verbs, create a focused sub-resource handler package rather than adding custom verb functions to an existing resource.
- Write expressive, direct, idiomatic Go. Favor clear domain names, short cohesive functions, and shallow structure over layers of indirection (no speculative repositories or abstract wrappers). Use comments sparingly—only for a non-obvious *why*, never to narrate what the code does.
- Keep tests straightforward and focused on app behavior. Write HTTP feature tests (`client.Get`, `client.Post`, etc.) with subsystem fakes where needed (for example `client.FakeSocial` for GitHub sign-in). Verify changes with real tests rather than throwaway scripts, and do not test framework behavior itself.

## Skills

Load the relevant skill under `.agents/skills/` when working on these areas:

- `writing-laravel-go-apps` — Locating version-matched framework docs, application structure, resource handlers, action functions, and Go style.
- `database-and-models` — Models, queries, relationships, forward-only migrations, schema builder, and factories.
- `validation-and-input` — Typed request bodies (`r.Validate`), query structs (`r.Query`), `validation.For` rules, and custom rules.
- `auth-and-authorization` — Session/request authentication, `models.CurrentUser`, `auth.Ability` policies, and permission checks.
- `queues-and-workflows` — Queued jobs, durable workflows, events, listeners, and scheduled tasks.
- `testing-laravel-go-apps` — Writing feature tests, database/factory/seeder setup, faking subsystems, and testing jobs and scheduled code directly.
- `inertia-frontend` — Building Inertia v3 + React + TypeScript pages, forms, shared props, and Vite Plus assets.
- `upgrading-laravel-go` — Upgrading `go.laravel.com` to the latest release and applying applicable changes from the bundled `docs/upgrade.md`.
