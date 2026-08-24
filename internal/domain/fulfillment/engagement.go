package fulfillment

import (
	"github.com/wyw14/cry-093/internal/domain/shared"
	"time"
)

type State string

const (
	Planned   State = "planned"
	CheckedIn State = "checked_in"
	Started   State = "started"
	Paused    State = "paused"
	Completed State = "completed"
	Disputed  State = "disputed"
	Cancelled State = "cancelled"
)

type Engagement struct {
	ID, TaskID, ProviderID, RequesterID string
	State                               State
	CheckInAt, StartAt, EndAt           *time.Time
	Pauses                              int
	Version                             int
}

func New(id, task, provider, requester string) Engagement {
	return Engagement{ID: id, TaskID: task, ProviderID: provider, RequesterID: requester, State: Planned, Version: 1}
}
func (e *Engagement) CheckIn(now time.Time) error {
	if e.State != Planned {
		return shared.Err(shared.InvalidState, "must be planned")
	}
	now = now.UTC()
	e.CheckInAt = &now
	e.State = CheckedIn
	e.Version++
	return nil
}
func (e *Engagement) Start(now time.Time) error {
	if e.State != CheckedIn {
		return shared.Err(shared.InvalidState, "must check in")
	}
	now = now.UTC()
	e.StartAt = &now
	e.State = Started
	e.Version++
	return nil
}
func (e *Engagement) Pause() error {
	if e.State != Started {
		return shared.Err(shared.InvalidState, "must be started")
	}
	e.State = Paused
	e.Pauses++
	e.Version++
	return nil
}
func (e *Engagement) Resume() error {
	if e.State != Paused {
		return shared.Err(shared.InvalidState, "must be paused")
	}
	e.State = Started
	e.Version++
	return nil
}
func (e *Engagement) Complete(now time.Time) error {
	if e.State != Started && e.State != Paused {
		return shared.Err(shared.InvalidState, "must be active")
	}
	now = now.UTC()
	e.EndAt = &now
	e.State = Completed
	e.Version++
	return nil
}
func (e *Engagement) Dispute() error {
	if e.State != Completed {
		return shared.Err(shared.InvalidState, "must be completed")
	}
	e.State = Disputed
	e.Version++
	return nil
}
func (e *Engagement) Cancel() error {
	if e.State == Completed || e.State == Disputed || e.State == Cancelled {
		return shared.Err(shared.InvalidState, "cannot cancel")
	}
	e.State = Cancelled
	e.Version++
	return nil
}
