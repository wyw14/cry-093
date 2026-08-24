package disputes

import (
	"fmt"
	"sort"
	"time"

	"github.com/wyw14/cry-093/internal/domain/shared"
)

type State string

const (
	Filed            State = "filed"
	AwaitingResponse State = "awaiting_response"
	EvidenceReview   State = "evidence_review"
	DecisionProposed State = "decision_proposed"
	Resolved         State = "resolved"
	Appealed         State = "appealed"
	Closed           State = "closed"
)

type Outcome string

const (
	ReleaseToProvider Outcome = "release_to_provider"
	RefundRequester   Outcome = "refund_requester"
	SplitSettlement   Outcome = "split_settlement"
	NoDecision        Outcome = "none"
)

type Evidence struct {
	ID        string
	AuthorID  string
	Kind      string
	Digest    string
	Summary   string
	CreatedAt time.Time
}

type Decision struct {
	ArbitratorID  string
	Outcome       Outcome
	ProviderShare int
	Reason        string
	DecidedAt     time.Time
}

type Case struct {
	ID            string
	TaskID        string
	RequesterID   string
	ProviderID    string
	OpenedBy      string
	Reason        string
	State         State
	Evidence      []Evidence
	Decision      Decision
	AppealReason  string
	OpenedAt      time.Time
	ResponseDueAt time.Time
	Version       int
}

func Open(id, task, requester, provider, openedBy, reason string, now time.Time) (Case, error) {
	if id == "" || task == "" || requester == "" || provider == "" || reason == "" {
		return Case{}, shared.Err(shared.InvalidInput, "dispute fields are required")
	}
	if openedBy != requester && openedBy != provider {
		return Case{}, shared.Err(shared.Forbidden, "only a participant can file a dispute")
	}
	return Case{
		ID:            id,
		TaskID:        task,
		RequesterID:   requester,
		ProviderID:    provider,
		OpenedBy:      openedBy,
		Reason:        reason,
		State:         Filed,
		OpenedAt:      now.UTC(),
		ResponseDueAt: now.UTC().Add(72 * time.Hour),
		Version:       1,
	}, nil
}

func (c *Case) RequestResponse() error {
	if c.State != Filed {
		return shared.Err(shared.InvalidState, "only a filed dispute can request a response")
	}
	c.State = AwaitingResponse
	c.Version++
	return nil
}

func (c *Case) AddEvidence(item Evidence) error {
	if c.State != Filed && c.State != AwaitingResponse && c.State != EvidenceReview {
		return shared.Err(shared.InvalidState, "evidence window is closed")
	}
	if item.ID == "" || item.AuthorID == "" || item.Digest == "" || item.Summary == "" {
		return shared.Err(shared.InvalidInput, "evidence metadata is incomplete")
	}
	if item.AuthorID != c.RequesterID && item.AuthorID != c.ProviderID {
		return shared.Err(shared.Forbidden, "evidence author is not a participant")
	}
	for _, existing := range c.Evidence {
		if existing.ID == item.ID || existing.Digest == item.Digest {
			return shared.Err(shared.Conflict, "duplicate evidence")
		}
	}
	item.CreatedAt = item.CreatedAt.UTC()
	c.Evidence = append(c.Evidence, item)
	sort.SliceStable(c.Evidence, func(i, j int) bool {
		if c.Evidence[i].CreatedAt.Equal(c.Evidence[j].CreatedAt) {
			return c.Evidence[i].ID < c.Evidence[j].ID
		}
		return c.Evidence[i].CreatedAt.Before(c.Evidence[j].CreatedAt)
	})
	c.State = EvidenceReview
	c.Version++
	return nil
}

func (c *Case) Propose(arbitrator string, outcome Outcome, providerShare int, reason string, now time.Time) error {
	if c.State != EvidenceReview && c.State != AwaitingResponse {
		return shared.Err(shared.InvalidState, "case is not ready for a decision")
	}
	if arbitrator == "" || arbitrator == c.RequesterID || arbitrator == c.ProviderID {
		return shared.Err(shared.Forbidden, "arbitrator must be independent")
	}
	if reason == "" {
		return shared.Err(shared.InvalidInput, "decision reason is required")
	}
	if outcome == SplitSettlement && (providerShare <= 0 || providerShare >= 100) {
		return shared.Err(shared.InvalidInput, "split provider share must be between 1 and 99")
	}
	if outcome == ReleaseToProvider {
		providerShare = 100
	}
	if outcome == RefundRequester {
		providerShare = 0
	}
	if outcome == NoDecision {
		return shared.Err(shared.InvalidInput, "decision outcome is required")
	}
	c.Decision = Decision{ArbitratorID: arbitrator, Outcome: outcome, ProviderShare: providerShare, Reason: reason, DecidedAt: now.UTC()}
	c.State = DecisionProposed
	c.Version++
	return nil
}

func (c *Case) Resolve() error {
	if c.State != DecisionProposed {
		return shared.Err(shared.InvalidState, "a proposed decision is required")
	}
	c.State = Resolved
	c.Version++
	return nil
}

func (c *Case) Appeal(actor, reason string) error {
	if c.State != Resolved {
		return shared.Err(shared.InvalidState, "only a resolved case can be appealed")
	}
	if actor != c.RequesterID && actor != c.ProviderID {
		return shared.Err(shared.Forbidden, "only a participant can appeal")
	}
	if reason == "" {
		return shared.Err(shared.InvalidInput, "appeal reason is required")
	}
	c.AppealReason = reason
	c.State = Appealed
	c.Version++
	return nil
}

func (c *Case) Close() error {
	if c.State != Resolved && c.State != Appealed {
		return shared.Err(shared.InvalidState, "case has no final decision")
	}
	c.State = Closed
	c.Version++
	return nil
}

func (c Case) SettlementShares(total int64) (provider, requester int64, err error) {
	if c.State != Resolved && c.State != Appealed && c.State != Closed {
		return 0, 0, shared.Err(shared.InvalidState, "decision is not effective")
	}
	if total < 0 {
		return 0, 0, shared.Err(shared.InvalidInput, "settlement amount cannot be negative")
	}
	provider = total * int64(c.Decision.ProviderShare) / 100
	requester = total - provider
	if provider+requester != total {
		return 0, 0, fmt.Errorf("settlement lost balance")
	}
	return provider, requester, nil
}
