package httptransport

import (
	"encoding/json"
	"github.com/wyw14/cry-093/internal/domain/shared"
	"net/http"
)

type ErrorResponse struct {
	Code      string `json:"code"`
	Message   string `json:"message"`
	RequestID string `json:"request_id"`
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
func writeError(w http.ResponseWriter, status int, err error, requestID string) {
	code := "internal_error"
	msg := err.Error()
	if d, ok := err.(*shared.DomainError); ok {
		code = string(d.Code)
		msg = d.Message
	}
	writeJSON(w, status, ErrorResponse{Code: code, Message: msg, RequestID: requestID})
}
