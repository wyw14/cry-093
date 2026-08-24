package reviews

import (
	"github.com/wyw14/cry-093/internal/domain/shared"
	"time"
)

type AppealStatus string

const (
	NoAppeal AppealStatus = "none"
	Open     AppealStatus = "open"
	Resolved AppealStatus = "resolved"
	Rejected AppealStatus = "rejected"
)

type Review struct {
	ID, TaskID, AuthorID, TargetID string
	Stars                          int
	Comment                        string
	CreatedAt                      time.Time
}
type Appeal struct {
	ID, TaskID, OpenedBy, Reason string
	Status                       AppealStatus
	Decision                     string
	DecidedAt                    *time.Time
}

func New(id, task, author, target, comment string, stars int, now time.Time) (Review, error) {
	if id == "" || task == "" || author == "" || target == "" || author == target {
		return Review{}, shared.Err(shared.InvalidInput, "review participants are invalid")
	}
	if stars < 1 || stars > 5 {
		return Review{}, shared.Err(shared.InvalidInput, "stars must be 1..5")
	}
	return Review{ID: id, TaskID: task, AuthorID: author, TargetID: target, Stars: stars, Comment: comment, CreatedAt: now.UTC()}, nil
}
func NewAppeal(id, task, opener, reason string) (Appeal, error) {
	if id == "" || task == "" || opener == "" || reason == "" {
		return Appeal{}, shared.Err(shared.InvalidInput, "appeal fields are required")
	}
	return Appeal{ID: id, TaskID: task, OpenedBy: opener, Reason: reason, Status: Open}, nil
}
func (a *Appeal) Resolve(decision string, now time.Time) error {
	if a.Status != Open {
		return shared.Err(shared.InvalidState, "appeal is not open")
	}
	if decision == "" {
		return shared.Err(shared.InvalidInput, "decision required")
	}
	now = now.UTC()
	a.Decision = decision
	a.DecidedAt = &now
	a.Status = Resolved
	return nil
}
func (a *Appeal) Reject(decision string, now time.Time) error {
	if a.Status != Open {
		return shared.Err(shared.InvalidState, "appeal is not open")
	}
	if decision == "" {
		return shared.Err(shared.InvalidInput, "decision required")
	}
	now = now.UTC()
	a.Decision = decision
	a.DecidedAt = &now
	a.Status = Rejected
	return nil
}
