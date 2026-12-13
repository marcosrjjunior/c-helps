package feature_test

import (
	"testing"

	"go.laravel.com/auth/social"
	"go.laravel.com/db"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestGuestsAreSentToTheLoginPage(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertRedirect("/login")
	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestPeopleCanSignInWithGitHub(t *testing.T) {
	client := tests.New(t)
	github := client.FakeSocial(social.GitHub, &social.Profile{
		ID:       "583231",
		Name:     "The Octocat",
		Nickname: "octocat",
		Email:    "octocat@github.com",
		Avatar:   "https://avatars.githubusercontent.com/u/583231",
	})

	github.Get("/auth/github/callback").AssertRedirect("/").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"github_id": "583231",
		"nickname":  "octocat",
		"points":    0,
	})
}

func TestReturningUsersKeepTheirAccountAndRefreshTheirProfile(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User, func(u *models.User) { u.GithubID = "583231" })

	github := client.FakeSocial(social.GitHub, &social.Profile{
		ID:       "583231",
		Nickname: "renamed",
		Avatar:   "https://example.com/new.png",
	})

	github.Get("/auth/github/callback").AssertRedirect("/").AssertAuthenticatedAs(&user)

	client.AssertDatabaseCount("users", 1)
	client.AssertDatabaseHas("users", db.Values{"id": user.ID, "nickname": "renamed"})
}

func TestCancellingGitHubSignInReturnsToLogin(t *testing.T) {
	client := tests.New(t)

	client.FakeSocialDenied(social.GitHub).Get("/auth/github/callback").AssertRedirect("/login").AssertGuest()
}

func TestUsersCanLogOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.ActingAs(&user).Post("/logout", nil).AssertRedirect("/login").AssertGuest()
}
