package users

import (
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	user, err := model.Query[models.User]().
		WithCount("questions", "answers").
		WithQuery("questions", func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
			return q.WithCount("answers").OrderByDesc("id")
		}).
		WithQuery("answers", func(q *model.Builder[models.Answer]) *model.Builder[models.Answer] {
			return q.With("question").OrderByDesc("id")
		}).
		FromRoute(r, "user")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Users/Show", inertia.Props{"user": user})
}
