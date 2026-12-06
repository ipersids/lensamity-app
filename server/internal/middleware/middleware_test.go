// AI-generated: tests for auth and recover middleware error responses.

package middleware

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func decodeErrorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", got)
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	return body.Error.Code
}

func TestStrictAuthWithoutCookie(t *testing.T) {
	called := false
	h := StrictAuth(nil)(func(http.ResponseWriter, *http.Request) { called = true })
	rec := httptest.NewRecorder()

	h(rec, httptest.NewRequest(http.MethodGet, "/api/auth/session", nil))

	if called {
		t.Fatal("next handler was called")
	}
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	if code := decodeErrorCode(t, rec); code != "unauthorized" {
		t.Fatalf("code = %q, want unauthorized", code)
	}
}

func TestRecover(t *testing.T) {
	h := Recover(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") }))
	rec := httptest.NewRecorder()

	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/test", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if code := decodeErrorCode(t, rec); code != "internal_error" {
		t.Fatalf("code = %q, want internal_error", code)
	}
}
