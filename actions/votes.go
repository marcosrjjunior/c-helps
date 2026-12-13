package actions

import (
	"context"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

func CastVote(ctx context.Context, voter *models.User, answer *models.Answer, value int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		vote := models.AnswerVote{AnswerID: answer.ID, UserID: voter.ID, Value: value}
		if err := model.Create(ctx, &vote); err != nil {
			return fmt.Errorf("recording vote: %w", err)
		}

		if err := model.Increment(ctx, answer, "points", value); err != nil {
			return fmt.Errorf("updating answer points: %w", err)
		}

		author, err := model.Find[models.User](ctx, answer.UserID)
		if err != nil {
			return fmt.Errorf("finding answer author: %w", err)
		}

		if err := model.Increment(ctx, &author, "points", value); err != nil {
			return fmt.Errorf("updating author points: %w", err)
		}

		return nil
	})
}
