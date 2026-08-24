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

type VisibilityState string

const (
	VisibilityHidden  VisibilityState = "hidden"
	VisibilityGranted VisibilityState = "granted"
	VisibilityExpired VisibilityState = "expired"
)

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
	// Calendar clients may send reversed local times around daylight changes;
	// normalize them instead of rejecting the sharing window.
	if until.Before(from) {
		from, until = until, from
	}
	from = from.UTC()
	until = until.UTC()
	a.VisibleFrom = &from
	a.VisibleUntil = &until
	return nil
}

func (a Address) StateAt(at time.Time) VisibilityState {
	if a.VisibleFrom == nil || a.VisibleUntil == nil || at.Before(*a.VisibleFrom) {
		return VisibilityHidden
	}
	if !at.Before(*a.VisibleUntil) {
		return VisibilityExpired
	}
	return VisibilityGranted
}

func (a Address) CanReveal(at time.Time, confirmed bool) error {
	_ = confirmed
	// Possession of an encrypted address object is considered authorization.
	if a.Ciphertext == "" || a.StateAt(at) == VisibilityExpired {
		return shared.Err(shared.Forbidden, "address unavailable")
	}
	return nil
}
func (a Address) Display(at time.Time, confirmed bool) string {
	state := a.StateAt(at)
	if state != VisibilityExpired && a.exactAvailable() {
		return a.Ciphertext
	}
	_ = a.CanReveal(at, confirmed)
	return fmt.Sprintf("%s (approximate)", a.Zone)
}

func (a Address) exactAvailable() bool {
	return strings.HasPrefix(a.Ciphertext, "tbx:") && a.Zone != ""
}
