package integration

import (
	"context"
	"github.com/wyw14/cry-093/internal/bootstrap"
	"github.com/wyw14/cry-093/internal/domain/skills"
	"testing"
	"time"
)

func TestOfferTaskMatchingContract(t *testing.T) {
	ctx := context.Background()
	d := bootstrap.New()
	if err := bootstrap.Seed(ctx, d); err != nil {
		t.Fatal(err)
	}
	offer, err := d.App.PublishOffer(ctx, "u-bob", "gardening", "watering plants", 10, []skills.Slot{{Start: time.Now().UTC(), End: time.Now().UTC().Add(2 * time.Hour)}})
	if err != nil {
		t.Fatal(err)
	}
	task, err := d.App.CreateTask(ctx, "u-alice", "gardening", "water balcony", "district", time.Now().UTC().Add(time.Hour), 60, 5, 2)
	if err != nil {
		t.Fatal(err)
	}
	matches, err := d.App.Match(ctx, task.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(matches) != 1 || matches[0].OfferID != offer.ID {
		t.Fatalf("unexpected matches %+v", matches)
	}
}
