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
		if offer.Status != skills.Published || offer.Skill != task.Skill || offer.RadiusKm < task.DistanceKm {
			continue
		}
		provider, ok := users[offer.OwnerID]
		if !ok || !provider.Active || provider.ID == requester.ID {
			continue
		}
		if !available(task, offer.Slots) {
			continue
		}
		score := provider.Reputation + (offer.RadiusKm-task.DistanceKm+1)*2
		reasons := []string{fmt.Sprintf("skill:%s", task.Skill), fmt.Sprintf("distance:%dkm", offer.RadiusKm)}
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
		if slot.Start.Before(task.End()) && task.Start.Before(slot.End) {
			return true
		}
	}
	return false
}

func Explain(c Candidate) string { return fmt.Sprintf("%s (%d): %v", c.UserID, c.Score, c.Reasons) }

func TimeBucket(t time.Time) string { return t.UTC().Format("2006-01-02 15:04") }
