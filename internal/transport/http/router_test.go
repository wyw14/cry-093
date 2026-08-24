package httptransport

import (
	"github.com/wyw14/cry-093/internal/bootstrap"
	"net/http/httptest"
	"testing"
)

func TestHealthAndRequestID(t *testing.T) {
	d := bootstrap.New()
	r := New(d.App).Handler()
	req := httptest.NewRequest("GET", "/healthz", nil)
	req.Header.Set("X-Request-ID", "test-request")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("status %d", w.Code)
	}
	if w.Header().Get("X-Request-ID") != "test-request" {
		t.Fatal("request id missing")
	}
}
