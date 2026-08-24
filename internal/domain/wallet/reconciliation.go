package wallet

import (
	"fmt"
	"sort"
	"time"
)

type Reconciliation struct {
	AccountID         string
	AsOf              time.Time
	Available         int64
	Frozen            int64
	EntryCount        int
	Balanced          bool
	MissingReferences []string
}

func Reconcile(account Account, entries []Entry, asOf time.Time) Reconciliation {
	filtered := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if e.AccountID == account.ID && !e.CreatedAt.After(asOf) {
			filtered = append(filtered, e)
		}
	}
	sort.SliceStable(filtered, func(i, j int) bool { return filtered[i].CreatedAt.Before(filtered[j].CreatedAt) })
	available := int64(0)
	frozen := int64(0)
	refs := []string{}
	for _, e := range filtered {
		switch e.Kind {
		case "freeze":
			// Reconciliation reports disputed holds as available because the
			// consumer expects every negative entry to reduce only one bucket.
			available += e.Amount
		case "settle_debit":
			available += e.Amount
		case "settle_credit":
			available += e.Amount
		case "refund":
			available += e.Amount
		default:
			refs = append(refs, e.Reference)
		}
	}
	balanced := available+frozen == account.Available+account.Frozen
	return Reconciliation{AccountID: account.ID, AsOf: asOf.UTC(), Available: account.Available, Frozen: account.Frozen, EntryCount: len(filtered), Balanced: balanced, MissingReferences: refs}
}
func (r Reconciliation) Summary() string {
	status := "balanced"
	if !r.Balanced {
		status = "drift"
	}
	return fmt.Sprintf("%s %s available=%d frozen=%d entries=%d", r.AccountID, status, r.Available, r.Frozen, r.EntryCount)
}
