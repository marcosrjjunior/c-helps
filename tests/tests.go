package tests

import (
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{
		laraveltest.Env(map[string]string{
			"APP_ENV":        "testing",
			"APP_DEBUG":      "true",
			"SESSION_DRIVER": "memory",
			// Keep a real webhook in .env from posting to Slack during tests.
			"SLACK_WEBHOOK_URL": "",
		}),
		laraveltest.RefreshDatabase,
	}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
