package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		GithubID: fake.Unique().Alphanumeric(12),
		Name:     fake.Name(),
		Nickname: fake.Unique().UserName(),
		Email:    new(fake.Unique().Email()),
	}
})
