package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestTheHomePageListsQuestions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	question := client.Create(factories.Question)

	client.ActingAs(&user).Get("/").
		AssertOK().
		AssertInertia("Questions/Index").
		AssertProp("questions.total", 1).
		AssertProp("questions.data.0.title", question.Title)
}

func TestQuestionsCanBeSearchedByTitle(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Question, func(q *models.Question) { q.Title = "How do I deploy to Forge?" })
	client.Create(factories.Question, func(q *models.Question) { q.Title = "Postgres index advice" })

	client.ActingAs(&user).Get("/?search=forge").
		AssertOK().
		AssertProp("questions.total", 1).
		AssertProp("questions.data.0.title", "How do I deploy to Forge?")
}

func TestUsersCanAskAQuestionWithTags(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "laravel" })

	client.ActingAs(&user).Post("/questions", url.Values{
		"title":  {"How do I run migrations?"},
		"text":   {"I can't find the migrate command anywhere."},
		"tags[]": {"laravel", "Database Setup"},
	}).AssertOK().AssertInertia("Questions/Show")

	question, err := model.Query[models.Question]().With("tags").Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if question.UserID != user.ID {
		t.Errorf("question belongs to user %d, want %d", question.UserID, user.ID)
	}

	if got := tagNames(question.Tags); got != "[database-setup laravel]" && got != "[laravel database-setup]" {
		t.Errorf("tags = %s, want laravel and database-setup", got)
	}

	client.AssertDatabaseCount("tags", 2)
}

func TestQuestionsAreValidated(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).From("/questions/create").
		Post("/questions", url.Values{"title": {"Short"}, "text": {""}}).
		AssertRedirectBackWithErrors("title", "text", "tags")

	client.AssertDatabaseEmpty("questions")
}

func TestOnlyTheAuthorCanChangeAQuestion(t *testing.T) {
	client := tests.New(t)
	question := client.Create(factories.Question)
	stranger := client.Create(factories.User)
	path := fmt.Sprintf("/questions/%d", question.ID)
	form := url.Values{"title": {"A brand new title"}, "text": {"With brand new details."}, "tags[]": {"go"}}

	asStranger := client.ActingAs(&stranger)
	asStranger.Get(path + "/edit").AssertForbidden()
	asStranger.Put(path, form).AssertForbidden()
	asStranger.Delete(path).AssertForbidden()

	asAuthor := client.ActingAs(question.User)
	asAuthor.Get(path + "/edit").AssertOK().AssertInertia("Questions/Edit")
	asAuthor.Put(path, form).AssertOK()
	client.AssertDatabaseHas("questions", db.Values{"id": question.ID, "title": "A brand new title"})

	asAuthor.Delete(path).AssertRedirect("/")
	client.AssertModelMissing(&question)
}

func TestTagPagesListTheirQuestions(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	tag := client.Create(factories.Tag, func(tag *models.Tag) { tag.Name = "postgres" })
	tagged := client.Create(factories.Question)
	client.Create(factories.Question)

	if err := model.Attach(client.Context(), &tagged, "tags", tag); err != nil {
		t.Fatal(err)
	}

	client.ActingAs(&user).Get("/tags/postgres").
		AssertOK().
		AssertInertia("Questions/Index").
		AssertProp("tag", "postgres").
		AssertProp("questions.total", 1).
		AssertProp("questions.data.0.id", tagged.ID)

	client.ActingAs(&user).Get("/tags/missing").AssertNotFound()
}

func TestProfilesShowAUsersActivity(t *testing.T) {
	client := tests.New(t)
	viewer := client.Create(factories.User)
	answer := client.Create(factories.Answer)

	client.ActingAs(&viewer).Get(fmt.Sprintf("/users/%d", answer.UserID)).
		AssertOK().
		AssertInertia("Users/Show").
		AssertProp("user.answers_count", 1).
		AssertProp("user.answers.0.question.id", answer.QuestionID).
		AssertPropMissing("user.email").
		AssertPropMissing("user.github_id")
}

func tagNames(tags []models.Tag) string {
	names := make([]string, len(tags))
	for i, tag := range tags {
		names[i] = tag.Name
	}

	return fmt.Sprint(names)
}

func TestEditingAQuestionReplacesItsTags(t *testing.T) {
	client := tests.New(t)
	question := client.Create(factories.Question)
	path := fmt.Sprintf("/questions/%d", question.ID)
	form := url.Values{"title": {"A brand new title"}, "text": {"With brand new details."}}

	form["tags[]"] = []string{"laravel", "postgres"}
	client.ActingAs(question.User).Put(path, form).AssertOK()

	form["tags[]"] = []string{"Laravel", "go"}
	client.ActingAs(question.User).Put(path, form).AssertOK()

	edited, err := model.Query[models.Question]().With("tags").Find(client.Context(), question.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got := tagNames(edited.Tags); got != "[go laravel]" && got != "[laravel go]" {
		t.Errorf("tags = %s, want go and laravel", got)
	}

	client.AssertDatabaseCount("tags", 3)
}

func TestPagesShowTheCompanyName(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"COMPANY_NAME": "Acme"}))
	user := client.Create(factories.User)

	client.ActingAs(&user).Get("/").AssertOK().AssertProp("company", "Acme")
}
