// AI-generated: tests for the Handle error adapter.

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lensamity/internal/apierr"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHandle(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"api error", apierr.New(http.StatusNotFound, "photo_not_found", "photo not found"), http.StatusNotFound, "photo_not_found"},
		{"wrapped api error", fmt.Errorf("load: %w", apierr.MalformedID), http.StatusBadRequest, "malformed_id"},
		{"unknown error", errors.New("db down"), http.StatusInternalServerError, "internal_error"},
		{"deadline", fmt.Errorf("query: %w", context.DeadlineExceeded), http.StatusGatewayTimeout, "timeout"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			h := Handle(func(http.ResponseWriter, *http.Request) error { return tt.err })

			h(rec, httptest.NewRequest(http.MethodGet, "/api/test", nil))

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			var body struct {
				Error struct {
					Code    string `json:"code"`
					Message string `json:"message"`
				} `json:"error"`
			}
			if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
				t.Fatalf("decode body: %v", err)
			}
			if body.Error.Code != tt.wantCode {
				t.Fatalf("code = %q, want %q", body.Error.Code, tt.wantCode)
			}
			if body.Error.Message == "" {
				t.Fatal("message is empty")
			}
		})
	}
}

func TestHandleCanceledWritesNothing(t *testing.T) {
	rec := httptest.NewRecorder()
	h := Handle(func(http.ResponseWriter, *http.Request) error { return context.Canceled })

	h(rec, httptest.NewRequest(http.MethodGet, "/api/test", nil))

	if rec.Body.Len() != 0 {
		t.Fatalf("body = %q, want empty", rec.Body.String())
	}
}

func TestHandleSuccessWritesNothingExtra(t *testing.T) {
	rec := httptest.NewRecorder()
	h := Handle(func(w http.ResponseWriter, _ *http.Request) error {
		w.WriteHeader(http.StatusNoContent)
		return nil
	})

	h(rec, httptest.NewRequest(http.MethodDelete, "/api/test", nil))

	if rec.Code != http.StatusNoContent || rec.Body.Len() != 0 {
		t.Fatalf("got %d %q, want 204 with empty body", rec.Code, rec.Body.String())
	}
}
