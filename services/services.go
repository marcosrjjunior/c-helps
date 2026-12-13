package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
)

type Services struct {
	Slack Slack
}

type Slack struct {
	// WebhookURL is the incoming webhook that new questions are announced to.
	// Leave it empty to turn the announcements off.
	WebhookURL string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Slack: Slack{WebhookURL: env.String("SLACK_WEBHOOK_URL", "")},
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
