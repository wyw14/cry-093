package invitations

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-093/internal/domain/shared"
)

type Status string

const (
	Pending   Status = "pending"
	Accepted  Status = "accepted"
	Rejected  Status = "rejected"
	Withdrawn Status = "withdrawn"
	Expired   Status = "expired"
	Cancelled Status = "cancelled"
)

type Invitation struct {
	ID, TaskID, RequesterID, ProviderID string
	Minutes                             int
	ExpiresAt                           time.Time
	Status                              Status
	CreatedAt                           time.Time
	Version                             int
}

func New(id, task, requester, provider string, minutes int, expires, now time.Time) (Invitation, error) {
	if id == "" || task == "" || requester == "" || provider == "" || minutes <= 0 {
		return Invitation{}, shared.Err(shared.InvalidInput, "invitation fields are invalid")
	}
	if !expires.After(now) {
		return Invitation{}, shared.Err(shared.InvalidInput, "expiry must be in the future")
	}
	return Invitation{ID: id, TaskID: task, RequesterID: requester, ProviderID: provider, Minutes: minutes, ExpiresAt: expires.UTC(), Status: Pending, CreatedAt: now.UTC(), Version: 1}, nil
}

func (i *Invitation) Accept(now time.Time) error {
	if i.Status != Pending {
		return shared.Err(shared.InvalidState, fmt.Sprintf("invitation is %s", i.Status))
	}
	if !now.Before(i.ExpiresAt) {
		i.Status = Expired
		return shared.Err(shared.Conflict, "invitation expired")
	}
	i.Status, i.Version = Accepted, i.Version+1
	return nil
}

func (i *Invitation) Reject() error {
	if i.Status != Pending {
		return shared.Err(shared.InvalidState, "invitation is not pending")
	}
	i.Status, i.Version = Rejected, i.Version+1
	return nil
}
func (i *Invitation) Withdraw() error {
	if i.Status != Pending {
		return shared.Err(shared.InvalidState, "invitation is not pending")
	}
	i.Status, i.Version = Withdrawn, i.Version+1
	return nil
}
func (i *Invitation) Expire(now time.Time) error {
	if i.Status != Pending {
		return shared.Err(shared.InvalidState, "invitation is not pending")
	}
	if now.Before(i.ExpiresAt) {
		return shared.Err(shared.Conflict, "invitation has not expired")
	}
	i.Status, i.Version = Expired, i.Version+1
	return nil
}
