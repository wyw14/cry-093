package notifications

import "time"

type Kind string

const (
	InvitationCreated  Kind = "invitation_created"
	InvitationAccepted Kind = "invitation_accepted"
	TaskCompleted      Kind = "task_completed"
	SettlementReleased Kind = "settlement_released"
	AppealOpened       Kind = "appeal_opened"
)

type Event struct {
	ID, UserID, TaskID string
	Kind               Kind
	Body               string
	CreatedAt          time.Time
	Attempts           int
	DeliveredAt        *time.Time
}

func New(id, user, task string, kind Kind, body string, at time.Time) Event {
	return Event{ID: id, UserID: user, TaskID: task, Kind: kind, Body: body, CreatedAt: at.UTC()}
}
func (e *Event) RecordAttempt() bool {
	if e.DeliveredAt != nil {
		return false
	}
	e.Attempts++
	return true
}
func (e *Event) MarkDelivered(at time.Time) {
	if e.DeliveredAt == nil {
		t := at.UTC()
		e.DeliveredAt = &t
	}
}
func (e Event) Retryable(max int) bool { return e.DeliveredAt == nil && e.Attempts < max }
