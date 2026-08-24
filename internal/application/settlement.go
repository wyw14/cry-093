package application

import (
	"context"
	"github.com/wyw14/cry-093/internal/domain/fulfillment"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"github.com/wyw14/cry-093/internal/domain/tasks"
	"github.com/wyw14/cry-093/internal/domain/wallet"
	"time"
)

type EngagementRepository interface {
	Get(context.Context, string) (fulfillment.Engagement, error)
	Put(context.Context, fulfillment.Engagement) error
}
type Ledger interface {
	Freeze(string, string, string, int64, time.Time) error
	Settle(string, string, string, string, string, int64, time.Time) error
	Refund(string, string, string, int64, time.Time) error
}
type SettlementService struct {
	Tasks       TaskRepository
	Engagements EngagementRepository
	Ledger      Ledger
	Clock       Clock
	IDs         IDGenerator
	Audit       AuditSink
}

func (s SettlementService) CheckIn(ctx context.Context, taskID, actor string) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if task.ProviderID != actor {
		return shared.Err(shared.Forbidden, "provider only")
	}
	e, err := s.Engagements.Get(ctx, taskID)
	if err != nil {
		return err
	}
	if err = e.CheckIn(s.Clock.Now()); err != nil {
		return err
	}
	return s.Engagements.Put(ctx, e)
}
func (s SettlementService) Start(ctx context.Context, taskID, actor string) error {
	e, err := s.Engagements.Get(ctx, taskID)
	if err != nil {
		return err
	}
	if actor != e.ProviderID {
		return shared.Err(shared.Forbidden, "provider only")
	}
	if err = e.Start(s.Clock.Now()); err != nil {
		return err
	}
	return s.Engagements.Put(ctx, e)
}
func (s SettlementService) Complete(ctx context.Context, taskID, actor string) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if actor != task.ProviderID {
		return shared.Err(shared.Forbidden, "provider only")
	}
	e, err := s.Engagements.Get(ctx, taskID)
	if err != nil {
		return err
	}
	if err = e.Complete(s.Clock.Now()); err != nil {
		return err
	}
	if err = task.Complete(); err != nil {
		return err
	}
	if err = s.Engagements.Put(ctx, e); err != nil {
		return err
	}
	return s.Tasks.PutTask(ctx, task)
}
func (s SettlementService) Confirm(ctx context.Context, taskID, actor string, amount int64, providerAccount, requesterAccount string) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Status != tasks.Completed {
		return shared.Err(shared.InvalidState, "task must be completed")
	}
	if actor != task.RequesterID {
		return shared.Err(shared.Forbidden, "requester confirmation required")
	}
	if err = s.Ledger.Settle(requesterAccount, providerAccount, task.ID, s.IDs.New(), s.IDs.New(), amount, s.Clock.Now()); err != nil {
		return err
	}
	return nil
}

var _ = wallet.Account{}
