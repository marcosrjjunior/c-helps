package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

type Answer struct {
	ID         int64     `json:"id"`
	QuestionID int64     `json:"question_id"`
	UserID     int64     `json:"user_id"`
	Points     int64     `json:"points" db:",default"`
	Text       string    `json:"text"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Question *Question `json:"question,omitzero" model:"belongs_to"`
}

type AnswerVote struct {
	ID        int64     `json:"id"`
	AnswerID  int64     `json:"answer_id"`
	UserID    int64     `json:"user_id"`
	Value     int64     `json:"value"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func UpdateAnswer(answer *Answer) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == answer.UserID)
	}
}

func DeleteAnswer(answer *Answer) auth.Ability[User] {
	return UpdateAnswer(answer)
}

func VoteOnAnswer(answer *Answer) auth.Ability[User] {
	return func(ctx context.Context, user *User) error {
		if user.ID == answer.UserID {
			return auth.Deny("You can't vote on your own answer.")
		}

		voted, err := model.Query[AnswerVote]().
			WhereEq("answer_id", answer.ID).
			WhereEq("user_id", user.ID).
			Exists(ctx)
		if err != nil {
			return err
		}

		if voted {
			return auth.Deny("You already voted on this answer.")
		}

		return nil
	}
}
