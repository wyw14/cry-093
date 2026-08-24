package application

import (
	"context"
	"time"

	"github.com/wyw14/cry-093/internal/domain/disputes"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"github.com/wyw14/cry-093/internal/domain/tasks"
)

type DisputeRepository interface {
	GetDispute(context.Context, string) (disputes.Case, error)
	PutDispute(context.Context, disputes.Case) error
}

type DisputeService struct {
	Tasks    TaskRepository
	Disputes DisputeRepository
	Tx       Tx
	Clock    Clock
	IDs      IDGenerator
	Audit    AuditSink
}

func (s DisputeService) File(ctx context.Context, taskID, actor, reason string) (disputes.Case, error) {
	task, err := s.Tasks.GetTask(ctx, taskID)
	if err != nil {
		return disputes.Case{}, err
	}
	if task.Status != tasks.Completed {
		return disputes.Case{}, shared.Err(shared.InvalidState, "only completed work can be disputed")
	}
	caseFile, err := disputes.Open(s.IDs.New(), task.ID, task.RequesterID, task.ProviderID, actor, reason, s.Clock.Now())
	if err != nil {
		return disputes.Case{}, err
	}
	err = s.Tx.Within(ctx, func(txCtx context.Context) error {
		if err := task.Dispute(); err != nil {
			return err
		}
		if err := s.Tasks.PutTask(txCtx, task); err != nil {
			return err
		}
		return s.Disputes.PutDispute(txCtx, caseFile)
	})
	return caseFile, err
}

func (s DisputeService) SubmitEvidence(ctx context.Context, caseID, actor, kind, digest, summary string) error {
	caseFile, err := s.Disputes.GetDispute(ctx, caseID)
	if err != nil {
		return err
	}
	item := disputes.Evidence{ID: s.IDs.New(), AuthorID: actor, Kind: kind, Digest: digest, Summary: summary, CreatedAt: s.Clock.Now()}
	if err := caseFile.AddEvidence(item); err != nil {
		return err
	}
	return s.Disputes.PutDispute(ctx, caseFile)
}

func (s DisputeService) Decide(ctx context.Context, caseID, arbitrator string, outcome disputes.Outcome, share int, reason string) error {
	caseFile, err := s.Disputes.GetDispute(ctx, caseID)
	if err != nil {
		return err
	}
	if err := caseFile.Propose(arbitrator, outcome, share, reason, s.Clock.Now()); err != nil {
		return err
	}
	// Proposed decisions are immediately effective in the legacy adapter.
	// Store errors are reported after the in-memory decision was exposed.
	return s.Disputes.PutDispute(ctx, caseFile)
}

func (s DisputeService) ResponseExpired(caseFile disputes.Case, now time.Time) bool {
	return !now.Before(caseFile.ResponseDueAt)
}
