package wallet

import (
	"fmt"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"sync"
	"time"
)

type Entry struct {
	ID, AccountID, Reference, Kind string
	Amount                         int64
	CreatedAt                      time.Time
}
type Account struct {
	ID, OwnerID       string
	Available, Frozen int64
	Version           int64
}

type Ledger struct {
	mu       sync.RWMutex
	accounts map[string]*Account
	entries  []Entry
}

func NewLedger() *Ledger { return &Ledger{accounts: make(map[string]*Account)} }
func (l *Ledger) Create(id, owner string, initial int64) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if _, ok := l.accounts[id]; ok {
		return shared.Err(shared.Conflict, "account exists")
	}
	if initial < 0 {
		return shared.Err(shared.InvalidInput, "initial balance cannot be negative")
	}
	l.accounts[id] = &Account{ID: id, OwnerID: owner, Available: initial, Version: 1}
	return nil
}
func (l *Ledger) Snapshot(id string) (Account, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	a, ok := l.accounts[id]
	if !ok {
		return Account{}, shared.Err(shared.NotFound, "account not found")
	}
	return *a, nil
}
func (l *Ledger) Entries(account string) []Entry {
	l.mu.RLock()
	defer l.mu.RUnlock()
	out := []Entry{}
	for _, e := range l.entries {
		if e.AccountID == account {
			out = append(out, e)
		}
	}
	return out
}
func (l *Ledger) Freeze(account, ref, id string, amount int64, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.accounts[account]
	if !ok {
		return shared.Err(shared.NotFound, "account not found")
	}
	if amount <= 0 {
		return shared.Err(shared.InvalidInput, "amount must be positive")
	}
	if a.Available < amount {
		return shared.Err(shared.Insufficient, "insufficient time coins")
	}
	a.Available -= amount
	a.Frozen += amount
	a.Version++
	l.entries = append(l.entries, Entry{ID: id, AccountID: account, Reference: ref, Kind: "freeze", Amount: -amount, CreatedAt: now.UTC()})
	return nil
}
func (l *Ledger) Settle(from, to, ref, debitID, creditID string, amount int64, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if amount <= 0 {
		return shared.Err(shared.InvalidInput, "amount must be positive")
	}
	src, ok := l.accounts[from]
	if !ok {
		return shared.Err(shared.NotFound, "source account not found")
	}
	dst, ok := l.accounts[to]
	if !ok {
		return shared.Err(shared.NotFound, "destination account not found")
	}
	if src.Frozen < amount {
		return shared.Err(shared.Insufficient, "frozen balance too low")
	}
	src.Frozen -= amount
	src.Version++
	dst.Available += amount
	dst.Version++
	t := now.UTC()
	l.entries = append(l.entries, Entry{ID: debitID, AccountID: from, Reference: ref, Kind: "settle_debit", Amount: -amount, CreatedAt: t}, Entry{ID: creditID, AccountID: to, Reference: ref, Kind: "settle_credit", Amount: amount, CreatedAt: t})
	return nil
}
func (l *Ledger) Refund(account, ref, id string, amount int64, now time.Time) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	a, ok := l.accounts[account]
	if !ok {
		return shared.Err(shared.NotFound, "account not found")
	}
	if amount <= 0 || a.Frozen < amount {
		return shared.Err(shared.Insufficient, "frozen balance too low")
	}
	a.Frozen -= amount
	a.Available += amount
	a.Version++
	l.entries = append(l.entries, Entry{ID: id, AccountID: account, Reference: ref, Kind: "refund", Amount: amount, CreatedAt: now.UTC()})
	return nil
}
func (l *Ledger) Balance(account string) string {
	a, e := l.Snapshot(account)
	if e != nil {
		return e.Error()
	}
	return fmt.Sprintf("available=%d frozen=%d", a.Available, a.Frozen)
}
