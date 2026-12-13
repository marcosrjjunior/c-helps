# c-helps

> This project was created in 2015 and was recently migrated to [Laravel Go](https://laravel.com/go/docs/installation) to try out a new language and structure. The app's logic was kept the same: questions, answers, tags, votes and points, GitHub sign-in (optionally limited to your company's organization) and the Slack announcements all work as they did in the original.

A Q&A app for a team, inspired by Stack Overflow. People sign in with GitHub to ask questions, answer them, tag them and vote on answers. New questions can be posted to a Slack channel.

## Stack

- [Laravel Go](https://laravel.com/go/docs/installation) (beta) for the backend: routing, models, migrations, validation, authorization and GitHub login.
- PostgreSQL.
- Inertia + React + TypeScript + Tailwind CSS on the frontend, using unstyled components from [UI SDK](https://ui-sdk.dev) (beta).

## Setup

Requirements: Go 1.27+, Bun, PostgreSQL, and the `laravel` CLI (`curl -fsSL https://laravel.com/install.sh | sh`).

1. Create a GitHub OAuth app (**Settings → Developer settings → OAuth Apps**). Set its callback URL to `http://localhost:8000/auth/github/callback`.

2. Copy the environment file with `cp .env.example .env`, then fill in your database and keys:

   ```ini
   DATABASE_URL=postgres://postgres@127.0.0.1/c_helps
   GITHUB_CLIENT_ID=...
   GITHUB_CLIENT_SECRET=...
   ```

   To post new questions to Slack, also set `SLACK_WEBHOOK_URL` to an [incoming webhook](https://api.slack.com/messaging/webhooks) for the channel you want. Leave it empty and the app works the same, without the Slack posts.

   Set `COMPANY_NAME` to your GitHub organization's login (its slug) to show it in the masthead. To let only members of that organization sign in, also set `GITHUB_ONLY_COMPANY=true`. Members must make their membership public on GitHub, under the organization's **People** tab.

3. Install, migrate (this creates the database if needed), and run:

   ```sh
   bun install
   laravel migrate --force        # add --seed for demo data
   laravel dev                    # open http://localhost:8000
   ```

## Development

```sh
go test ./...          # feature tests (uses throwaway copies of the database)
bun run types:check    # TypeScript
bun run check          # lint + format
bun run build          # production assets
```

For production, build the assets and the binary, then run it:

```sh
bun run build && go build -o app . && ./app migrate --force && ./app
```

## Screenshots

![Latest questions on the home page](.github/screenshots/home.png)

![A question with its answers](.github/screenshots/question.png)

New questions announced in Slack:

![Slack announcement for a new question](https://cloud.githubusercontent.com/assets/5287262/11325776/c9def434-913d-11e5-8141-74d26b5bda18.png)
