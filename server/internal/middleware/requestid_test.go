// AI-generated: tests for request ID middleware and log handler.

package middleware

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID(t *testing.T) {
	var seen string
	h := RequestID(http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		seen = requestIDFrom(r.Context())
	}))
	req := httptest.NewRequest(http.MethodGet, "/api/test", nil)
	req.Header.Set(requestIDHeader, "client-sent")
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, req)

	if seen == "" || seen == "client-sent" {
		t.Fatalf("id = %q, want a server-generated id", seen)
	}
	if got := rec.Header().Get(requestIDHeader); got != seen {
		t.Fatalf("response header = %q, context = %q", got, seen)
	}
}

func TestRequestIDLogHandler(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(RequestIDLogHandler(slog.NewTextHandler(&buf, nil)))
	ctx := context.WithValue(context.Background(), requestIDKey, "req-1")

	logger.InfoContext(ctx, "hello")

	if !strings.Contains(buf.String(), "request_id=req-1") {
		t.Fatalf("log = %q, want request_id=req-1", buf.String())
	}
}
