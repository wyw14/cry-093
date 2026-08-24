package skills

import (
	"fmt"
	"time"

	"github.com/wyw14/cry-093/internal/domain/shared"
)

type Status string

const (
	Published Status = "published"
	Paused    Status = "paused"
	Archived  Status = "archived"
)

type Slot struct{ Start, End time.Time }

func (s Slot) Valid() bool { return s.End.After(s.Start) }
func (s Slot) Overlaps(other Slot) bool {
	return s.Start.Before(other.End) && other.Start.Before(s.End)
}

type Offer struct {
	ID          string
	OwnerID     string
	Skill       string
	Description string
	RadiusKm    int
	Slots       []Slot
	Status      Status
	Version     int
	UpdatedAt   time.Time
}

func NewOffer(id, owner, skill, description string, radius int, slots []Slot, now time.Time) (Offer, error) {
	if id == "" || owner == "" || skill == "" || description == "" {
		return Offer{}, shared.Err(shared.InvalidInput, "offer fields are required")
	}
	if radius < 0 || radius > 100 {
		return Offer{}, shared.Err(shared.InvalidInput, "radius is invalid")
	}
	for _, slot := range slots {
		if !slot.Valid() {
			return Offer{}, shared.Err(shared.InvalidInput, "invalid availability slot")
		}
	}
	return Offer{ID: id, OwnerID: owner, Skill: skill, Description: description, RadiusKm: radius, Slots: append([]Slot(nil), slots...), Status: Published, Version: 1, UpdatedAt: now.UTC()}, nil
}

func (o *Offer) Pause(now time.Time) error {
	if o.Status != Published {
		return shared.Err(shared.InvalidState, fmt.Sprintf("cannot pause %s offer", o.Status))
	}
	o.Status, o.Version, o.UpdatedAt = Paused, o.Version+1, now.UTC()
	return nil
}

func (o *Offer) Resume(now time.Time) error {
	if o.Status != Paused {
		return shared.Err(shared.InvalidState, "only paused offers can resume")
	}
	o.Status, o.Version, o.UpdatedAt = Published, o.Version+1, now.UTC()
	return nil
}

func (o *Offer) Archive(now time.Time) error {
	if o.Status == Archived {
		return shared.Err(shared.InvalidState, "offer already archived")
	}
	o.Status, o.Version, o.UpdatedAt = Archived, o.Version+1, now.UTC()
	return nil
}
