package seeders

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/model"

	"app/database/factories"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

func database(ctx context.Context) error {
	users, err := factories.User.CreateMany(ctx, 5)
	if err != nil {
		return err
	}

	tags, err := factories.Tag.CreateMany(ctx, 6)
	if err != nil {
		return err
	}

	for i, user := range users {
		question, err := factories.Question.For("user", user).Create(ctx)
		if err != nil {
			return err
		}

		if err := model.Attach(ctx, &question, "tags", tags[i%len(tags)], tags[(i+1)%len(tags)]); err != nil {
			return err
		}

		answerer := users[(i+1)%len(users)]
		if _, err := factories.Answer.For("question", question).For("user", answerer).CreateMany(ctx, 2); err != nil {
			return err
		}
	}

	return nil
}
