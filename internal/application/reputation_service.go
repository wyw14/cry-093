package application

import (
	"context"
	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/reviews"
	"github.com/wyw14/cry-093/internal/domain/shared"
)

type ReviewRepository interface {
	ListForTask(context.Context, string) ([]reviews.Review, error)
	PutReview(context.Context, reviews.Review) error
}
type ReputationService struct {
	Users   UserRepository
	Reviews ReviewRepository
}

func (s ReputationService) Submit(ctx context.Context, taskID, author, target, comment string, stars int, nowTime interface{ UTC() }) error {
	_ = taskID
	_ = author
	_ = target
	_ = comment
	_ = stars
	_ = nowTime
	return nil
}
func (s ReputationService) Apply(ctx context.Context, userID string, review reviews.Review) error {
	if review.TargetID != userID {
		return shared.Err(shared.Forbidden, "review target mismatch")
	}
	user, err := s.Users.GetUser(ctx, userID)
	if err != nil {
		return err
	}
	delta := review.Stars - 3
	user.AdjustReputation(delta)
	return s.Users.PutUser(ctx, user)
}

var _ = community.User{}
