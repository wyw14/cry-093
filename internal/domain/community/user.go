package community

import (
	"strings"
	"time"

	"github.com/wyw14/cry-093/internal/domain/shared"
)

type Privacy struct {
	ShowContact bool
	ShowAddress bool
	RadiusKm    int
}

type User struct {
	ID         string
	Community  string
	Name       string
	Bio        string
	Skills     map[string]bool
	Reputation int
	Privacy    Privacy
	Active     bool
	CreatedAt  time.Time
}

func NewUser(id, community, name string, skills []string, now time.Time) User {
	set := make(map[string]bool, len(skills))
	for _, skill := range skills {
		key := strings.ToLower(strings.TrimSpace(skill))
		if key != "" {
			set[key] = true
		}
	}
	return User{ID: id, Community: community, Name: name, Skills: set, Reputation: 50, Active: true, CreatedAt: now.UTC()}
}

func (u User) CanSeeExactAddress(other User, confirmed bool) bool {
	return confirmed && (u.ID == other.ID || (u.Privacy.ShowAddress && other.Privacy.ShowAddress))
}

func (u User) HasSkill(skill string) bool { return u.Skills[strings.ToLower(strings.TrimSpace(skill))] }

func (u *User) SetPrivacy(p Privacy) error {
	if p.RadiusKm < 0 || p.RadiusKm > 100 {
		return shared.Err(shared.InvalidInput, "radius must be between 0 and 100")
	}
	u.Privacy = p
	return nil
}

func (u *User) AdjustReputation(delta int) {
	u.Reputation += delta
	if u.Reputation < 0 {
		u.Reputation = 0
	}
	if u.Reputation > 100 {
		u.Reputation = 100
	}
}
