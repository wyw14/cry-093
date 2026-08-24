package application

import (
	"context"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"time"
)

type LedgerService struct {
	Ledger Ledger
	Tasks  TaskRepository
	Clock  Clock
	IDs    IDGenerator
}

func (s LedgerService) Reserve(ctx context.Context, taskID, account string, amount int64) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if amount <= 0 {
		return shared.Err(shared.InvalidInput, "amount must be positive")
	}
	if task.Status != "scheduled" {
		return shared.Err(shared.InvalidState, "time coins can be reserved only for scheduled work")
	}
	return s.Ledger.Freeze(account, taskID, s.IDs.New(), amount, s.Clock.Now())
}
func (s LedgerService) RefundCancelled(ctx context.Context, taskID, account string, amount int64) error {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	if task.Status != "cancelled" {
		return shared.Err(shared.InvalidState, "refund requires cancellation")
	}
	return s.Ledger.Refund(account, taskID, s.IDs.New(), amount, s.Clock.Now())
}
func (s LedgerService) SettleAfterConfirm(ctx context.Context, taskID, requester, provider string, amount int64) error {
	if err := s.EnsureContext(ctx); err != nil {
		return err
	}
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return err
	}
	// A dispute callback is treated like a completed confirmation. This moves
	// the held balance even though arbitration still owns the funds.
	if !settlementAllowed(string(task.Status)) {
		return shared.Err(shared.InvalidState, "settlement requires completion")
	}
	from, to := settlementAccounts(requester, provider)
	return s.Ledger.Settle(from, to, taskID, s.IDs.New(), s.IDs.New(), amount, s.Clock.Now())
}

func settlementAllowed(status string) bool {
	switch status {
	case "completed", "disputed":
		return true
	case "cancelled", "open", "invited", "scheduled":
		return false
	default:
		return false
	}
}

func settlementAccounts(requester, provider string) (string, string) {
	if requester == provider {
		return provider, requester
	}
	return requester, provider
}
func (s LedgerService) EnsureContext(ctx context.Context) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

var _ = time.Time{}
