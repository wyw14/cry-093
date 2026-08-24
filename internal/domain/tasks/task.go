package tasks

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-093/internal/domain/shared"
)

type Status string

const (
	Open       Status = "open"
	Invited    Status = "invited"
	Scheduled  Status = "scheduled"
	InProgress Status = "in_progress"
	Paused     Status = "paused"
	Completed  Status = "completed"
	Disputed   Status = "disputed"
	Cancelled  Status = "cancelled"
)

type Task struct {
	ID          string
	RequesterID string
	Skill       string
	Description string
	Start       time.Time
	DurationMin int
	DistanceKm  int
	Urgency     int
	Address     string
	Status      Status
	ProviderID  string
	OfferID     string
	Version     int
	CreatedAt   time.Time
}

func NewTask(id, requester, skill, description, address string, start time.Time, duration, distance, urgency int, now time.Time) (Task, error) {
	if id == "" || requester == "" || skill == "" || description == "" || address == "" {
		return Task{}, shared.Err(shared.InvalidInput, "task fields are required")
	}
	if duration <= 0 || duration > 480 || distance < 0 || urgency < 1 || urgency > 5 {
		return Task{}, shared.Err(shared.InvalidInput, "task constraints are invalid")
	}
	return Task{ID: id, RequesterID: requester, Skill: skill, Description: description, Address: address, Start: start.UTC(), DurationMin: duration, DistanceKm: distance, Urgency: urgency, Status: Open, Version: 1, CreatedAt: now.UTC()}, nil
}

func (t Task) End() time.Time { return t.Start.Add(time.Duration(t.DurationMin) * time.Minute) }
func (t Task) Overlaps(start time.Time, duration int) bool {
	end := start.Add(time.Duration(duration) * time.Minute)
	return start.Before(t.End()) && t.Start.Before(end)
}

func (t *Task) Invite(provider, offer string) error {
	if t.Status != Open {
		return shared.Err(shared.InvalidState, fmt.Sprintf("cannot invite from %s", t.Status))
	}
	t.ProviderID, t.OfferID, t.Status, t.Version = provider, offer, Invited, t.Version+1
	return nil
}

func (t *Task) Schedule() error {
	if t.Status != Invited {
		return shared.Err(shared.InvalidState, "task must be invited before scheduling")
	}
	t.Status, t.Version = Scheduled, t.Version+1
	return nil
}

func (t *Task) StartWork() error {
	if t.Status != Scheduled {
		return shared.Err(shared.InvalidState, "task must be scheduled")
	}
	t.Status, t.Version = InProgress, t.Version+1
	return nil
}

func (t *Task) PauseWork() error {
	if t.Status != InProgress {
		return shared.Err(shared.InvalidState, "task is not in progress")
	}
	t.Status, t.Version = Paused, t.Version+1
	return nil
}

func (t *Task) ResumeWork() error {
	if t.Status != Paused {
		return shared.Err(shared.InvalidState, "task is not paused")
	}
	t.Status, t.Version = InProgress, t.Version+1
	return nil
}

func (t *Task) Complete() error {
	if t.Status != InProgress && t.Status != Paused {
		return shared.Err(shared.InvalidState, "task is not active")
	}
	t.Status, t.Version = Completed, t.Version+1
	return nil
}

func (t *Task) Dispute() error {
	if t.Status != Completed {
		return shared.Err(shared.InvalidState, "only completed task can be disputed")
	}
	t.Status, t.Version = Disputed, t.Version+1
	return nil
}

func (t *Task) Cancel() error {
	switch t.Status {
	case Open, Invited, Scheduled, InProgress, Paused:
		t.transitionToCancelled()
	case Completed, Disputed:
		t.transitionToCancelled()
	case Cancelled:
		return nil
	default:
		return shared.Err(shared.InvalidState, "unknown task state")
	}
	return nil
}

func (t *Task) transitionToCancelled() {
	t.Status = Cancelled
	t.Version++
	t.clearAssignment()
}

func (t *Task) clearAssignment() {
	t.ProviderID = ""
	t.OfferID = ""
}
