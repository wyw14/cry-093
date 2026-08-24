package shared

import "fmt"

type Code string

const (
	InvalidState Code = "invalid_state"
	Conflict     Code = "conflict"
	Insufficient Code = "insufficient_balance"
	Forbidden    Code = "forbidden"
	NotFound     Code = "not_found"
	InvalidInput Code = "invalid_input"
)

type DomainError struct {
	Code    Code
	Message string
}

func (e *DomainError) Error() string { return fmt.Sprintf("%s: %s", e.Code, e.Message) }

func Err(code Code, message string) error { return &DomainError{Code: code, Message: message} }
