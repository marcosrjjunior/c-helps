package feature_test

import (
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/httpclienttest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/notificationtest"
	"go.laravel.com/slack"

	"app/database/factories"
	"app/models"
	"app/notifications"
	"app/tests"
)

var newQuestion = url.Values{
	"title":  {"How do I run migrations?"},
	"text":   {"I can't find the migrate command anywhere."},
	"tags[]": {"laravel"},
}

func TestNewQuestionsAreAnnouncedOnSlack(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SLACK_WEBHOOK_URL": "https://hooks.slack.com/services/T000/B000/XXXX",
	}))
	outbox := notificationtest.New(client)
	user := client.Create(factories.User, func(u *models.User) { u.Nickname = "octocat" })

	client.ActingAs(&user).Post("/questions", newQuestion).AssertOK()

	outbox.AssertSent(func(asked notificationtest.Sent[notifications.QuestionAsked]) bool {
		message, ok := asked.Message[slack.Message]()

		return ok && !asked.Queued &&
			asked.Notification.Author == "octocat" &&
			strings.Contains(asked.Notification.URL, "/questions/") &&
			strings.Contains(string(message.Text), "How do I run migrations?")
	})
}

func TestQuestionsArePostedWithoutSlackConfigured(t *testing.T) {
	client := tests.New(t)
	outbox := notificationtest.New(client)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/questions", newQuestion).AssertOK().AssertInertia("Questions/Show")

	outbox.AssertNotSent[notifications.QuestionAsked]()
}

func TestQuestionsArePostedEvenWhenSlackIsDown(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"SLACK_WEBHOOK_URL": "https://hooks.slack.com/services/T000/B000/XXXX",
	}))
	slackAPI := httpclienttest.New(client).Respond("hooks.slack.com/*", httpclienttest.Status(500))
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/questions", newQuestion).AssertOK().AssertInertia("Questions/Show")

	slackAPI.AssertSentCount(1)
	if _, err := model.Query[models.Question]().Sole(client.Context()); err != nil {
		t.Fatalf("question was not saved: %v", err)
	}
}
