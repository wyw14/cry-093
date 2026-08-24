package ids

import (
	"crypto/rand"
	"encoding/hex"
)

type Generator interface{ New() string }
type Random struct{}

func (Random) New() string {
	b := make([]byte, 12)
	if _, err := rand.Read(b); err != nil {
		return "fallback-id"
	}
	return hex.EncodeToString(b)
}

type Sequence struct {
	Prefix string
	N      int
}

func (s *Sequence) New() string { s.N++; return s.Prefix + "-" + string(rune('0'+s.N)) }
