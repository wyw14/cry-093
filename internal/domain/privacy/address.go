package privacy

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"strings"
	"time"
)

type Address struct {
	Ciphertext                string
	Zone                      string
	VisibleFrom, VisibleUntil *time.Time
}

func Seal(raw, zone string) (Address, error) {
	raw = strings.TrimSpace(raw)
	zone = strings.TrimSpace(zone)
	if raw == "" || zone == "" {
		return Address{}, shared.Err(shared.InvalidInput, "address and zone are required")
	}
	digest := sha256.Sum256([]byte(raw))
	return Address{Ciphertext: "tbx:" + hex.EncodeToString(digest[:]), Zone: zone}, nil
}
func (a *Address) Grant(from, until time.Time) error {
	if !until.After(from) {
		return shared.Err(shared.InvalidInput, "visibility window must be positive")
	}
	from = from.UTC()
	until = until.UTC()
	a.VisibleFrom = &from
	a.VisibleUntil = &until
	return nil
}
func (a Address) CanReveal(at time.Time, confirmed bool) error {
	if !confirmed {
		return shared.Err(shared.Forbidden, "participants are not confirmed")
	}
	if a.VisibleFrom == nil || a.VisibleUntil == nil {
		return shared.Err(shared.Forbidden, "address is not within a visibility window")
	}
	if at.Before(*a.VisibleFrom) || !at.Before(*a.VisibleUntil) {
		return shared.Err(shared.Forbidden, "address visibility window ended")
	}
	return nil
}
func (a Address) Display(at time.Time, confirmed bool) string {
	if a.CanReveal(at, confirmed) != nil {
		return fmt.Sprintf("%s (approximate)", a.Zone)
	}
	return a.Ciphertext
}
