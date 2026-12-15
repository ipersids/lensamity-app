package auth

import (
	"bufio"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const (
	pwnedPasswordsURL  = "https://api.pwnedpasswords.com"
	breachCheckTimeout = time.Second
	maxRangeBodyBytes  = 1 << 20
)

type BreachChecker interface {
	IsBreached(ctx context.Context, password string) (bool, error)
}

type PwnedPasswords struct {
	baseURL string
	client  *http.Client
	timeout time.Duration
}

func NewPwnedPasswords() *PwnedPasswords {
	return &PwnedPasswords{
		baseURL: pwnedPasswordsURL,
		client:  &http.Client{},
		timeout: breachCheckTimeout,
	}
}

func (p *PwnedPasswords) IsBreached(ctx context.Context, password string) (bool, error) {
	sum := sha1.Sum([]byte(password))
	hash := strings.ToUpper(hex.EncodeToString(sum[:]))
	prefix, suffix := hash[:5], hash[5:]

	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, p.baseURL+"/range/"+prefix, nil)
	if err != nil {
		return false, fmt.Errorf("pwned passwords: build request: %w", err)
	}
	req.Header.Set("Add-Padding", "true")
	req.Header.Set("User-Agent", "lensamity")

	resp, err := p.client.Do(req)
	if err != nil {
		return false, fmt.Errorf("pwned passwords: request: %w", err)
	}
	defer func() {
		_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, maxRangeBodyBytes))
		_ = resp.Body.Close()
	}()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("pwned passwords: unexpected status %d", resp.StatusCode)
	}

	count, err := breachCount(io.LimitReader(resp.Body, maxRangeBodyBytes), suffix)
	if err != nil {
		return false, fmt.Errorf("pwned passwords: %w", err)
	}
	return count > 0, nil
}

func breachCount(body io.Reader, suffix string) (int, error) {
	scanner := bufio.NewScanner(body)
	for scanner.Scan() {
		lineSuffix, count, ok := strings.Cut(strings.TrimSpace(scanner.Text()), ":")
		if !ok || !strings.EqualFold(lineSuffix, suffix) {
			continue
		}
		n, err := strconv.Atoi(count)
		if err != nil {
			return 0, fmt.Errorf("parse count %q: %w", count, err)
		}
		return n, nil
	}
	if err := scanner.Err(); err != nil {
		return 0, fmt.Errorf("read response: %w", err)
	}
	return 0, nil
}

func (s *AuthService) checkBreached(ctx context.Context, password string) error {
	if s.breach == nil {
		return nil
	}

	breached, err := s.breach.IsBreached(ctx, password)
	if err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("%w: breach check: %w", ErrInternal, ctxErr)
		}
		slog.WarnContext(ctx, "breach check skipped", "error", err)
		return nil
	}
	if breached {
		return ErrPasswordBreached
	}
	return nil
}
