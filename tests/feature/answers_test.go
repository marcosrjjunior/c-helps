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

	asStranger := client.ActingAs(&stranger)
	asStranger.Get(path + "/edit").AssertForbidden()
	asStranger.Put(path, form).AssertForbidden()
	asStranger.Delete(path).AssertForbidden()

	asAuthor := client.ActingAs(answer.User)
	asAuthor.Put(path, form).AssertOK()
	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "text": "An improved answer text."})

	asAuthor.Delete(path).AssertRedirect(fmt.Sprintf("/questions/%d", answer.QuestionID))
	client.AssertModelMissing(&answer)
}

func TestVotingMovesTheAnswerAndAuthorPoints(t *testing.T) {
	client := tests.New(t)
	answer := client.Create(factories.Answer)
	upvoter := client.Create(factories.User)
	anotherUpvoter := client.Create(factories.User)
	path := fmt.Sprintf("/answers/%d/votes", answer.ID)

	client.ActingAs(&upvoter).Post(path, url.Values{"direction": {"up"}}).AssertOK()
	client.ActingAs(&anotherUpvoter).Post(path, url.Values{"direction": {"up"}}).AssertOK()

	client.AssertDatabaseHas("answers", db.Values{"id": answer.ID, "points": 2})
	client.AssertDatabaseHas("users", db.Values{"id": answer.UserID, "points": 2})

	downvoter := client.Create(factories.User)
	client.ActingAs(&downvoter).Post(path, url.Values{"direction": {"down"}}).AssertOK()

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
