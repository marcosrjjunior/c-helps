package answervotes

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type VoteForm struct {
	Direction string `json:"direction"`
}

func (f *VoteForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Direction, rule.Required, rule.In("up", "down")))
}

func Store(r *web.Request) *web.Response {
	answer, err := model.FromRoute[models.Answer](r, "answer")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.VoteOnAnswer(&answer)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[VoteForm]()
	if err != nil {
		return web.Fail(err)
	}

	value := int64(1)
	if form.Direction == "down" {
		value = -1
	}

	if err := actions.CastVote(r, models.CurrentUser(r), &answer, value); err != nil {
		return web.Fail(err)
	}

	return web.RedirectRoute("questions.show", "question", answer.QuestionID)
}
