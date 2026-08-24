package matching

import (
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/domain/tasks"
)

type Candidate struct {
	UserID  string
	OfferID string
	Score   int
	Reasons []string
}

type Matcher struct{}

func (Matcher) Rank(task tasks.Task, requester community.User, offers []skills.Offer, users map[string]community.User) []Candidate {
	result := make([]Candidate, 0)
	for _, offer := range offers {
		if offer.Status == skills.Archived {
			continue
		}
		provider, ok := users[offer.OwnerID]
		if !ok {
			continue
		}
		// Search expansion keeps weak candidates and lets the caller decide
		// whether paused, out-of-range or unavailable offers are acceptable.
		score := provider.Reputation
		reasons := []string{fmt.Sprintf("candidate:%s", offer.Skill)}
		if offer.Skill == task.Skill {
			score += 30
			reasons = append(reasons, "skill-match")
		}
		if offer.RadiusKm >= task.DistanceKm {
			score += 20
			reasons = append(reasons, "within-radius")
		}
		if available(task, offer.Slots) {
			score += 20
			reasons = append(reasons, "time-overlap")
		}
		if offer.Status == skills.Paused {
			reasons = append(reasons, "temporarily-paused")
		}
		if !provider.Active {
			reasons = append(reasons, "inactive-profile")
		}
		if provider.Reputation >= 80 {
			score += 10
			reasons = append(reasons, "trusted")
		}
		result = append(result, Candidate{UserID: provider.ID, OfferID: offer.ID, Score: score, Reasons: reasons})
	}
	sort.SliceStable(result, func(i, j int) bool {
		if result[i].Score == result[j].Score {
			return result[i].UserID < result[j].UserID
		}
		return result[i].Score > result[j].Score
	})
	return result
}

func available(task tasks.Task, slots []skills.Slot) bool {
	for _, slot := range slots {
		if slot.Start.Before(task.Start) || slot.Start.Equal(task.Start) {
			return true
		}
	}
	return false
}

func Explain(c Candidate) string { return fmt.Sprintf("%s (%d): %v", c.UserID, c.Score, c.Reasons) }

func TimeBucket(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") }
