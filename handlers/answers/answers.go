package answers

import (
	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type AnswerForm struct {
	Text string `json:"text"`
}

func (f *AnswerForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Text, rule.Required, rule.Min(10)))
}

func Store(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}

	answer := models.Answer{UserID: models.CurrentUser(r).ID, Text: form.Text}
	if err := model.CreateRelated(r, &question, "answers", &answer); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Answer posted!")

	return web.RedirectRoute("questions.show", "question", &question)
}

func Edit(r *web.Request) *web.Response {
	answer, err := model.Query[models.Answer]().With("question").FromRoute(r, "answer")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateAnswer(&answer)); err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Answers/Edit", inertia.Props{"answer": answer})
}

func Update(r *web.Request) *web.Response {
	answer, err := model.FromRoute[models.Answer](r, "answer")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateAnswer(&answer)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[AnswerForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := model.Update(r, &answer, db.Values{"text": form.Text}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Answer updated.")

	return web.RedirectRoute("questions.show", "question", answer.QuestionID)
}

func Destroy(r *web.Request) *web.Response {
	answer, err := model.FromRoute[models.Answer](r, "answer")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteAnswer(&answer)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &answer); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Answer deleted.")

	return web.RedirectRoute("questions.show", "question", answer.QuestionID)
}
