package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

const (
	breachedPassword = "correcthorsebatterystaple"
	breachedSuffix   = "17727EAB0E800E62A776C76381DEFBC4145"
	paddingSuffix    = "D674E9941633A406440F91EE00179C1452C"
	strongPassword   = "vX9#qLm2!rT7wPz4kd"
)

func readRangeFixture(t *testing.T) []byte {
	t.Helper()
	body, err := os.ReadFile("testdata/pwned-range-BFD36.txt")
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	return body
}

func TestBreachCount(t *testing.T) {
	t.Parallel()

	body := readRangeFixture(t)

	tests := []struct {
		name   string
		suffix string
		want   int
	}{
		{name: "breached suffix", suffix: breachedSuffix, want: 4173},
		{name: "lowercase suffix", suffix: strings.ToLower(breachedSuffix), want: 4173},
		{name: "padding suffix", suffix: paddingSuffix, want: 0},
		{name: "unknown suffix", suffix: "00000000000000000000000000000000000", want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := breachCount(strings.NewReader(string(body)), tt.suffix)
			if err != nil {
				t.Fatalf("breachCount() error = %v", err)
			}
			if got != tt.want {
				t.Fatalf("breachCount() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestPwnedPasswordsIsBreached(t *testing.T) {
	t.Parallel()

	body := readRangeFixture(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/range/BFD36" {
			t.Errorf("path = %q, want /range/BFD36", r.URL.Path)
		}
		if got := r.Header.Get("Add-Padding"); got != "true" {
			t.Errorf("Add-Padding = %q, want true", got)
		}
		if got := r.Header.Get("User-Agent"); got != "lensamity" {
			t.Errorf("User-Agent = %q, want lensamity", got)
		}
		_, _ = w.Write(body)
	}))
	defer server.Close()

	checker := &PwnedPasswords{baseURL: server.URL, client: server.Client(), timeout: time.Second}

	breached, err := checker.IsBreached(context.Background(), breachedPassword)
	if err != nil {
		t.Fatalf("IsBreached() error = %v", err)
	}
	if !breached {
		t.Fatal("IsBreached() = false, want true")
	}
}

func TestCheckBreachedFailsOpen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		handler http.HandlerFunc
	}{
		{
			name: "server error",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
			},
		},
		{
			name: "slow response",
			handler: func(w http.ResponseWriter, r *http.Request) {
				select {
				case <-time.After(time.Second):
				case <-r.Context().Done():
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			server := httptest.NewServer(tt.handler)
			defer server.Close()

			s := &AuthService{breach: &PwnedPasswords{
				baseURL: server.URL,
				client:  server.Client(),
				timeout: 50 * time.Millisecond,
			}}

			if err := s.checkBreached(context.Background(), breachedPassword); err != nil {
				t.Fatalf("checkBreached() error = %v, want nil", err)
			}
		})
	}
}

type countingChecker struct {
	breached bool
	calls    int
}

func (c *countingChecker) IsBreached(context.Context, string) (bool, error) {
	c.calls++
	return c.breached, nil
}

func TestSignupBreachCheck(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		password  string
		wantErr   error
		wantCalls int
	}{
		{name: "too short skips check", password: "short", wantErr: ErrPasswordTooShort, wantCalls: 0},
		{name: "breached password rejected", password: strongPassword, wantErr: ErrPasswordBreached, wantCalls: 1},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			checker := &countingChecker{breached: true}
			s := &AuthService{breach: checker}

			_, err := s.Signup(context.Background(), "alice", "", tt.password)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("Signup() error = %v, want %v", err, tt.wantErr)
			}
			if checker.calls != tt.wantCalls {
				t.Fatalf("checker calls = %d, want %d", checker.calls, tt.wantCalls)
			}
		})
	}
}
