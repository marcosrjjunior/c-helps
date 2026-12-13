package feature_test

import (
	"fmt"
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestUsersCanAnswerAQuestion(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)
	question := client.Create(factories.Question)

	client.ActingAs(&user).
		Post(fmt.Sprintf("/questions/%d/answers", question.ID), url.Values{"text": {"Run laravel migrate --force."}}).
		AssertOK().
		AssertInertia("Questions/Show").
		AssertProp("question.answers.0.text", "Run laravel migrate --force.")

	answer, err := model.Query[models.Answer]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	if answer.UserID != user.ID || answer.QuestionID != question.ID {
		t.Errorf("answer belongs to user %d on question %d, want user %d on question %d",
			answer.UserID, answer.QuestionID, user.ID, question.ID)
	}
}

func TestOnlyTheAuthorCanChangeAnAnswer(t *testing.T) {
	client := tests.New(t)
	answer := client.Create(factories.Answer)
	stranger := client.Create(factories.User)
	path := fmt.Sprintf("/answers/%d", answer.ID)
	form := url.Values{"text": {"An improved answer text."}}

	as := client.ActingAs(&stranger)
	as.Get(path + "/edit").AssertForbidden()
	as.Put(path, form).AssertForbidden()
	as.Delete(path).AssertForbidden()

	author := client.ActingAs(answer.User)
	author.Put(path, form).AssertOK()
	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "text": "An improved answer text."})

	author.Delete(path).AssertRedirect(fmt.Sprintf("/questions/%d", answer.QuestionID))
	client.AssertModelMissing(&answer)
}

func TestVotingMovesTheAnswerAndAuthorPoints(t *testing.T) {
	client := tests.New(t)
	answer := client.Create(factories.Answer)
	first := client.Create(factories.User)
	second := client.Create(factories.User)
	path := fmt.Sprintf("/answers/%d/votes", answer.ID)

	client.ActingAs(&first).Post(path, url.Values{"direction": {"up"}}).AssertOK()
	client.ActingAs(&second).Post(path, url.Values{"direction": {"up"}}).AssertOK()

	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "points": 2})
	client.AssertDatabaseHas("users", db.Values{"id": answer.UserID, "points": 2})

	third := client.Create(factories.User)
	client.ActingAs(&third).Post(path, url.Values{"direction": {"down"}}).AssertOK()

	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "points": 1})
	client.AssertDatabaseHas("users", db.Values{"id": answer.UserID, "points": 1})
}

func TestUsersVoteOnceAndNeverOnTheirOwnAnswer(t *testing.T) {
	client := tests.New(t)
	answer := client.Create(factories.Answer)
	voter := client.Create(factories.User)
	path := fmt.Sprintf("/answers/%d/votes", answer.ID)

	client.ActingAs(answer.User).Post(path, url.Values{"direction": {"up"}}).AssertForbidden()

	client.ActingAs(&voter).Post(path, url.Values{"direction": {"up"}}).AssertOK()
	client.ActingAs(&voter).Post(path, url.Values{"direction": {"up"}}).AssertForbidden()

	client.AssertDatabaseCount("answer_votes", 1)
	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "points": 1})
}

func TestVotesMustGoUpOrDown(t *testing.T) {
	client := tests.New(t)
	answer := client.Create(factories.Answer)
	voter := client.Create(factories.User)

	client.ActingAs(&voter).From("/").
		Post(fmt.Sprintf("/answers/%d/votes", answer.ID), url.Values{"direction": {"sideways"}}).
		AssertRedirectBackWithErrors("direction")

	client.AssertDatabaseEmpty("answer_votes")
}
