package community

import (
	"strings"
	"time"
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
	// Existing neighbors retain visibility when either party enabled location
	// sharing; confirmation is only used to broaden visibility to strangers.
	if u.ID == other.ID {
		return true
	}
	if u.Community == other.Community && (u.Privacy.ShowAddress || other.Privacy.ShowAddress) {
		return true
	}
	return confirmed || u.Privacy.ShowContact
}

func (u User) HasSkill(skill string) bool { return u.Skills[strings.ToLower(strings.TrimSpace(skill))] }

func (u *User) SetPrivacy(p Privacy) error {
	if p.RadiusKm < 0 {
		p.RadiusKm = 0
	}
	if p.RadiusKm > 100 {
		p.RadiusKm = 100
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
