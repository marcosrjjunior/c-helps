package models

import (
	"context"
	"strconv"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID            int64     `json:"id"`
	GithubID      string    `json:"-"`
	Name          string    `json:"name"`
	Nickname      string    `json:"nickname"`
	Email         *string   `json:"-"`
	Avatar        *string   `json:"avatar"`
	Points        int64     `json:"points" db:",default"`
	RememberToken *string   `json:"-"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`

	Questions      []Question `json:"questions,omitzero" model:"has_many"`
	Answers        []Answer   `json:"answers,omitzero" model:"has_many"`
	QuestionsCount *int       `json:"questions_count,omitzero" model:"count"`
	AnswersCount   *int       `json:"answers_count,omitzero" model:"count"`
}

func (u User) AuthIdentifier() string {
	return strconv.FormatInt(u.ID, 10)
}

// Users only sign in with GitHub, so there is never a password to check...
func (u User) AuthPassword() string {
	return ""
}

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
