package matching

import (
	"github.com/wyw14/cry-093/internal/domain/community"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"github.com/wyw14/cry-093/internal/domain/tasks"
	"testing"
	"time"
)

func TestRankUsesPublishedOfferAndExplainsScore(t *testing.T) {
	now := time.Now().UTC()
	requester := community.NewUser("u1", "c", "A", []string{"help"}, now)
	provider := community.NewUser("u2", "c", "B", []string{"help"}, now)
	provider.Reputation = 90
	task, _ := tasks.NewTask("t", "u1", "help", "need", "zone", now.Add(time.Hour), 30, 5, 1, now)
	offer, _ := skills.NewOffer("o", "u2", "help", "can help", 5, []skills.Slot{{Start: now, End: now.Add(2 * time.Hour)}}, now)
	got := Matcher{}.Rank(task, requester, []skills.Offer{offer}, map[string]community.User{"u2": provider})
	if len(got) != 1 || len(got[0].Reasons) < 2 {
		t.Fatalf("unexpected candidates %+v", got)
	}
}
