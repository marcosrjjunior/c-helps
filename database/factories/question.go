package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var Question = factory.New(func(fake *factory.Faker) models.Question {
	return models.Question{
		Title: fake.Sentence(),
		Text:  fake.Paragraph(),
	}
}).For("user", User)

var Answer = factory.New(func(fake *factory.Faker) models.Answer {
	return models.Answer{Text: fake.Paragraph()}
}).For("question", Question).For("user", User)

var Tag = factory.New(func(fake *factory.Faker) models.Tag {
	return models.Tag{Name: fake.Unique().Slug()}
})
