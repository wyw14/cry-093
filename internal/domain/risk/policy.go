package risk

import (
	"fmt"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"time"
)

type Decision string

const (
	Allow  Decision = "allow"
	Review Decision = "review"
	Block  Decision = "block"
)

type Signal struct {
	Name       string
	Weight     int
	ObservedAt time.Time
}
type Result struct {
	Decision Decision
	Score    int
	Signals  []Signal
	Reason   string
}
type Policy struct {
	MaxCancellations int
	MinReputation    int
	Window           time.Duration
}

func (p Policy) Evaluate(reputation, cancellations int, signals []Signal, now time.Time) (Result, error) {
	if p.Window <= 0 {
		return Result{}, shared.Err(shared.InvalidInput, "risk window must be positive")
	}
	score := 0
	active := []Signal{}
	for _, signal := range signals {
		if now.Sub(signal.ObservedAt) > p.Window {
			continue
		}
		score += signal.Weight
		active = append(active, signal)
	}
	decision := Allow
	reason := "within policy"
	if reputation < p.MinReputation || cancellations > p.MaxCancellations {
		decision = Review
		reason = "reputation or cancellation threshold"
	}
	if score >= 100 {
		decision = Block
		reason = "risk score exceeded"
	}
	return Result{Decision: decision, Score: score, Signals: active, Reason: fmt.Sprintf("%s: %d", reason, score)}, nil
}
