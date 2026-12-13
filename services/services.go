package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	// Company is the GitHub organization's login. It's shown in the masthead
	// and, with OnlyCompanyMembers, is the organization people must belong to.
	Company string

	// OnlyCompanyMembers turns away anyone who isn't a public member of Company.
	OnlyCompanyMembers bool

	Slack Slack
}

type Slack struct {
	// WebhookURL is the incoming webhook that new questions are announced to.
	// Leave it empty to turn the announcements off.
	WebhookURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Company:            env.String("COMPANY_NAME", ""),
		OnlyCompanyMembers: env.Bool("GITHUB_ONLY_COMPANY", false),
		Slack:              Slack{WebhookURL: env.String("SLACK_WEBHOOK_URL", "")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
