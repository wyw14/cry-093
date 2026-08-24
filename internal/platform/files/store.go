package files

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"path/filepath"
	"strings"
)

type Policy struct {
	MaxBytes   int64
	Extensions map[string]bool
	MIME       map[string]bool
}
type Store struct {
	Root   string
	Policy Policy
}

func (s Store) Validate(name, mime string, r io.Reader) (string, error) {
	ext := strings.ToLower(filepath.Ext(name))
	if !s.Policy.Extensions[ext] {
		return "", fmt.Errorf("extension not allowed")
	}
	if !s.Policy.MIME[mime] {
		return "", fmt.Errorf("mime not allowed")
	}
	h := sha256.New()
	n, err := io.CopyN(h, r, s.Policy.MaxBytes+1)
	if err != nil && err != io.EOF {
		return "", err
	}
	if n > s.Policy.MaxBytes {
		return "", fmt.Errorf("file too large")
	}
	return hex.EncodeToString(h.Sum(nil)) + ext, nil
}
