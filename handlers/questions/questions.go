package questions

import (
	"context"
	"net/url"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type QuestionForm struct {
	Title string   `json:"title"`
	Text  string   `json:"text"`
	Tags  []string `json:"tags"`
}

func (f *QuestionForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(7), rule.Max(255)),
		rule.Field(&f.Text, rule.Required, rule.Min(10)),
		rule.Field(&f.Tags, rule.Required, rule.Max(5), rule.Each(rule.Required, rule.Max(30))),
	)
}

type Filters struct {
	Search string `json:"search"`
}

func Index(r *web.Request) *web.Response {
	var filters Filters
	if err := r.QueryInto(&filters); err != nil {
		return web.Fail(err)
	}

	questions, err := Listing().
		When(filters.Search != "", func(q *model.Builder[models.Question]) *model.Builder[models.Question] {
			return q.WhereLike("title", "%"+filters.Search+"%", false)
		}).
		Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Questions/Index", inertia.Props{
		"questions": questions.Appends(url.Values{"search": {filters.Search}}),
		"filters":   filters,
	})
}

// Listing is the query behind every list of questions, loading what each row shows...
func Listing() *model.Builder[models.Question] {
	return model.Query[models.Question]().
		With("user", "tags").
		WithCount("answers").
		WithSum("answers", "points").
		OrderByDesc("id")
}

func Create(r *web.Request) *web.Response {
	tags, err := tagNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Questions/Create", inertia.Props{"tags": tags})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	question := models.Question{
		UserID: user.ID,
		Title:  form.Title,
		Text:   form.Text,
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Create(ctx, &question); err != nil {
			return err
		}

		return actions.SyncTags(ctx, &question, form.Tags)
	})
	if err != nil {
		return web.Fail(err)
	}

	r.Background(func(ctx context.Context) error {
		return actions.AnnounceQuestion(ctx, &question, user)
	})

	inertia.Flash(r, "success", "Question posted!")

	return web.RedirectRoute("questions.show", "question", &question)
}

func Show(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().
		With("user", "tags").
		WithQuery("answers", func(q *model.Builder[models.Answer]) *model.Builder[models.Answer] {
			return q.With("user").OrderByDesc("points").OrderBy("id")
		}).
		FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)

	canUpdate, err := auth.Can(r, models.UpdateQuestion(&question))
	if err != nil {
		return web.Fail(err)
	}

	editable := []int64{}
	answerIDs := make([]int64, 0, len(question.Answers))
	for _, answer := range question.Answers {
		answerIDs = append(answerIDs, answer.ID)
		if answer.UserID == user.ID {
			editable = append(editable, answer.ID)
		}
	}

	voted, err := model.Query[models.AnswerVote]().
		WhereEq("user_id", user.ID).
		WhereIn("answer_id", answerIDs).
		Pluck[int64](r, "answer_id")
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Questions/Show", inertia.Props{
		"question":          question,
		"canUpdate":         canUpdate,
		"editableAnswerIds": editable,
		"votedAnswerIds":    voted,
	})
}

func Edit(r *web.Request) *web.Response {
	question, err := model.Query[models.Question]().With("tags").FromRoute(r, "question")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	tags, err := tagNames(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Questions/Edit", inertia.Props{"question": question, "tags": tags})
}

func Update(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.UpdateQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[QuestionForm]()
	if err != nil {
		return web.Fail(err)
	}

	err = db.Transaction(r, func(ctx context.Context) error {
		if err := model.Update(ctx, &question, db.Values{"title": form.Title, "text": form.Text}); err != nil {
			return err
		}

		return actions.SyncTags(ctx, &question, form.Tags)
	})
	if err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Question updated.")

	return web.RedirectRoute("questions.show", "question", &question)
}

func Destroy(r *web.Request) *web.Response {
	question, err := model.FromRoute[models.Question](r, "question")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.DeleteQuestion(&question)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &question); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "success", "Question deleted.")

	return web.RedirectRoute("home")
}

func tagNames(ctx context.Context) ([]string, error) {
	return model.Query[models.Tag]().OrderBy("name").Pluck[string](ctx, "name")
}
