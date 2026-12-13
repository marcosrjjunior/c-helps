package notifications

import (
	"go.laravel.com/notification"
	"go.laravel.com/slack"
)

type QuestionAsked struct {
	Title     string
	URL       string
	Author    string
	AvatarURL string
}

func (n QuestionAsked) Messages(notification.Routes) (notification.Messages, error) {
	section := slack.Section{Text: slack.Markdownf("*%s*", slack.Link(n.URL, n.Title))}
	if n.AvatarURL != "" {
		section.Accessory = slack.Image{URL: n.AvatarURL, AltText: n.Author}
	}

	return notification.Messages{
		Channels: []any{slack.Message{
			Text: slack.Markdownf("New question created: %s", n.Title),
			Blocks: []slack.Block{
				slack.Context{Elements: []slack.ContextElement{slack.Markdownf("New question created by %s", n.Author)}},
				section,
			},
		}},
	}, nil
}
