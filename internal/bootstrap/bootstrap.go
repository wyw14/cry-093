package bootstrap

import (
	"context"
	"github.com/wyw14/cry-093/internal/application"
	"github.com/wyw14/cry-093/internal/platform/clock"
	"github.com/wyw14/cry-093/internal/platform/ids"
	"github.com/wyw14/cry-093/internal/repository/postgres"
	"time"
)

type Dependencies struct {
	App   application.Service
	Store *postgres.Memory
}

func New() Dependencies {
	store := postgres.NewMemory()
	return Dependencies{Store: store, App: application.Service{Users: store, Offers: store, Tasks: store, Invitations: store, Audit: store, Clock: clock.Real{}, IDs: ids.Random{}, Notify: &application.LocalNotifier{}}}
}
func Seed(ctx context.Context, d Dependencies) error {
	now := time.Now().UTC()
	alice := d.Store.Users["u-alice"]
	if alice.ID != "" {
		return nil
	}
	alice = communityUser("u-alice", "c-shanghai", "Alice", []string{"gardening", "language"}, now)
	bob := communityUser("u-bob", "c-shanghai", "Bob", []string{"gardening", "repair"}, now)
	if err := d.Store.PutUser(ctx, alice); err != nil {
		return err
	}
	return d.Store.PutUser(ctx, bob)
}
