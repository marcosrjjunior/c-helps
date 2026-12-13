package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/notification"
	"go.laravel.com/slack"
	"go.laravel.com/urls"

	"app/models"
	"app/notifications"
	"app/services"
)

func SyncTags(ctx context.Context, question *models.Question, names []string) error {
	var ids []int64
	for _, name := range normalizeTags(names) {
		tag, _, err := model.FirstOrCreate[models.Tag](ctx, db.Values{"name": name}, nil)
		if err != nil {
			return fmt.Errorf("finding tag %q: %w", name, err)
		}
		ids = append(ids, tag.ID)
	}

	if _, err := model.Sync(ctx, question, "tags", ids); err != nil {
		return fmt.Errorf("syncing tags: %w", err)
	}

	return nil
}

func normalizeTags(names []string) []string {
	seen := map[string]bool{}
	normalized := make([]string, 0, len(names))

	for _, name := range names {
		name = NormalizeTag(name)
		if name != "" && !seen[name] {
			seen[name] = true
			normalized = append(normalized, name)
		}
	}

	return normalized
}

// Tags become part of a URL, so they're kept lowercase with dashes for spaces...
func NormalizeTag(name string) string {
	return strings.Join(strings.Fields(strings.ToLower(name)), "-")
}

// AnnounceQuestion posts the new question to Slack when SLACK_WEBHOOK_URL is set.
func AnnounceQuestion(ctx context.Context, question *models.Question, author *models.User) error {
	webhook := services.From(ctx).Slack.WebhookURL
	if webhook == "" {
		return nil
	}

	link, err := urls.Route(ctx, "questions.show", "question", question.ID)
	if err != nil {
		return err
	}

	asked := notifications.QuestionAsked{
		Title:  question.Title,
		URL:    link,
		Author: author.Nickname,
	}
	if author.Avatar != nil {
		asked.AvatarURL = *author.Avatar
	}

	return notification.Send(ctx, asked, notification.Routes{"slack": slack.Route{Webhook: webhook}})
}
