package handler

import (
	"context"
	"fmt"
	"lensamity/internal/auth"
	"lensamity/internal/middleware"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeAuthService struct {
	authService
	err error
}

func (f *fakeAuthService) Signup(context.Context, string, string, string) (*auth.SignupResponse, error) {
	return nil, f.err
}

func (f *fakeAuthService) Login(context.Context, string, string) (*auth.LoginResult, error) {
	return nil, f.err
}

func (f *fakeAuthService) UpdatePassword(context.Context, auth.UpdatePasswordParams) (*auth.UpdatePasswordResult, error) {
	return nil, f.err
}

func (f *fakeAuthService) SessionOwner(context.Context, uuid.UUID) (*auth.SessionOwnerResult, error) {
	return nil, f.err
}

func TestAuthHandlerErrors(t *testing.T) {
	signup := func() *http.Request {
		return httptest.NewRequest(http.MethodPost, "/api/auth/signup", strings.NewReader(`{"username":"alice","password":"secret"}`))
	}
	updatePassword := func() *http.Request {
		r := authedRequest(http.MethodPut, "/api/users/me/password", `{"oldPassword":"old","newPassword":"new"}`)
		r.AddCookie(&http.Cookie{Name: middleware.SessionCookieName, Value: "token"})
		return r
	}

	tests := []struct {
		name       string
		serviceErr error
		call       func(h *AuthHandler) apiFunc
		req        func() *http.Request
		wantStatus int
		wantCode   string
	}{
		{"signup missing fields", nil, func(h *AuthHandler) apiFunc { return h.Signup }, func() *http.Request {
			return httptest.NewRequest(http.MethodPost, "/api/auth/signup", strings.NewReader(`{"username":"alice"}`))
		}, http.StatusBadRequest, "missing_fields"},
		{"signup username taken", auth.ErrUsernameUnavailable, func(h *AuthHandler) apiFunc { return h.Signup }, signup, http.StatusConflict, "username_taken"},
		{"signup invalid username", auth.ErrUsernameInvalid, func(h *AuthHandler) apiFunc { return h.Signup }, signup, http.StatusBadRequest, "invalid_username"},
		{"signup weak password", auth.ErrPasswordTooWeak, func(h *AuthHandler) apiFunc { return h.Signup }, signup, http.StatusBadRequest, "invalid_password"},
		{"signup breached password", auth.ErrPasswordBreached, func(h *AuthHandler) apiFunc { return h.Signup }, signup, http.StatusBadRequest, "invalid_password"},
		{"signup timeout", fmt.Errorf("create user timeout: %w", context.DeadlineExceeded), func(h *AuthHandler) apiFunc { return h.Signup }, signup, http.StatusGatewayTimeout, "timeout"},
		{"login wrong password", auth.ErrInvalidCredentials, func(h *AuthHandler) apiFunc { return h.Login }, func() *http.Request {
			return httptest.NewRequest(http.MethodPost, "/api/auth/login", strings.NewReader(`{"username":"alice","password":"x"}`))
		}, http.StatusUnauthorized, "invalid_credentials"},
		{"password wrong old", auth.ErrInvalidCredentials, func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusBadRequest, "invalid_old_password"},
		{"password too short", fmt.Errorf("%w: %w", auth.ErrNewPasswordValidation, auth.ErrPasswordTooShort), func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusBadRequest, "invalid_new_password"},
		{"password breached", fmt.Errorf("%w: %w", auth.ErrNewPasswordValidation, auth.ErrPasswordBreached), func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusBadRequest, "invalid_new_password"},
		{"password unchanged", fmt.Errorf("%w: %w", auth.ErrNewPasswordValidation, auth.ErrPasswordUnchanged), func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusBadRequest, "invalid_new_password"},
		{"password changed elsewhere", auth.ErrPasswordChanged, func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusConflict, "password_changed"},
		{"password session revoked", auth.ErrInvalidSession, func(h *AuthHandler) apiFunc { return h.UpdateMyPassword }, updatePassword, http.StatusUnauthorized, "unauthorized"},
		{"session user gone", auth.ErrInvalidCredentials, func(h *AuthHandler) apiFunc { return h.Session }, func() *http.Request {
			return authedRequest(http.MethodGet, "/api/auth/session", "")
		}, http.StatusUnauthorized, "unauthorized"},
		{"availability missing param", nil, func(h *AuthHandler) apiFunc { return h.UsernameAvailability }, func() *http.Request {
			return httptest.NewRequest(http.MethodGet, "/api/auth/username-availability", nil)
		}, http.StatusBadRequest, "missing_fields"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &AuthHandler{authService: &fakeAuthService{err: tt.serviceErr}}
			rec := httptest.NewRecorder()

			Handle(tt.call(h))(rec, tt.req())

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", rec.Code, tt.wantStatus)
			}
			if code := errorCode(t, rec); code != tt.wantCode {
				t.Fatalf("code = %q, want %q", code, tt.wantCode)
			}
		})
	}
}
