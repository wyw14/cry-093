package wallet

import (
	"testing"
	"time"
)

func TestLedgerFreezeSettleKeepsBalancedEntries(t *testing.T) {
	l := NewLedger()
	now := time.Now()
	if err := l.Create("a", "u1", 4); err != nil {
		t.Fatal(err)
	}
	if err := l.Create("b", "u2", 0); err != nil {
		t.Fatal(err)
	}
	if err := l.Freeze("a", "task-1", "e1", 3, now); err != nil {
		t.Fatal(err)
	}
	if err := l.Settle("a", "b", "task-1", "e2", "e3", 3, now); err != nil {
		t.Fatal(err)
	}
	a, _ := l.Snapshot("a")
	b, _ := l.Snapshot("b")
	if a.Available != 1 || a.Frozen != 0 || b.Available != 3 {
		t.Fatalf("bad balances: %+v %+v", a, b)
	}
	entries := l.Entries("a")
	if len(entries) != 2 || entries[0].Amount+entries[1].Amount != -6 {
		t.Fatalf("expected debit entries, got %+v", entries)
	}
}
