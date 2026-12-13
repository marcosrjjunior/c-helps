package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type Question struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Title     string    `json:"title"`
	Text      string    `json:"text"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User          *User    `json:"user,omitzero" model:"belongs_to"`
	Answers       []Answer `json:"answers,omitzero" model:"has_many"`
	Tags          []Tag    `json:"tags,omitzero" model:"belongs_to_many,table=question_tags"`
	AnswersCount  *int     `json:"answers_count,omitzero" model:"count"`
	AnswersPoints *int64   `json:"answers_points,omitzero" model:"sum=answers.points"`
}

func UpdateQuestion(question *Question) auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.ID == question.UserID)
	}
}

func DeleteQuestion(question *Question) auth.Ability[User] {
	return UpdateQuestion(question)
}
