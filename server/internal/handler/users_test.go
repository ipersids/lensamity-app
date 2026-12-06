// AI-generated: tests for users handler error responses.

package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"lensamity/internal/auth"
	"lensamity/internal/middleware"
	"lensamity/internal/users"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/google/uuid"
)

type fakeUserService struct {
	userService
	err error
}

func (f *fakeUserService) GetUserProfile(context.Context, string) (*users.GetUserProfileResult, error) {
	return nil, f.err
}

func (f *fakeUserService) GetUserPhotos(context.Context, users.GetUserPhotosParams) (*users.GetUserPhotosResult, error) {
	return nil, f.err
}

func (f *fakeUserService) GetUserPhotoByID(context.Context, users.GetUserPhotoByIDParams) (*users.GetUserPhotoByIDResult, error) {
	return nil, f.err
}

func (f *fakeUserService) UpdateProfile(context.Context, users.UpdateProfileParams) error {
	return f.err
}

func (f *fakeUserService) UpdateUsername(context.Context, users.UpdateUsernameParams) (string, error) {
	return "", f.err
}

func authedRequest(method, target, body string) *http.Request {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	ctx := context.WithValue(r.Context(), middleware.UserIDKey, uuid.New())
	ctx = context.WithValue(ctx, middleware.UsernameKey, "alice")
	return r.WithContext(ctx)
}

func errorCode(t *testing.T, rec *httptest.ResponseRecorder) string {
	t.Helper()
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(rec.Body).Decode(&body); err != nil {
		t.Fatalf("decode body: %v", err)
	}
	if body.Error.Message == "" {
		t.Fatal("message is empty")
	}
	return body.Error.Code
}

func TestUserHandlerErrors(t *testing.T) {
	photoID := uuid.New().String()

	tests := []struct {
		name       string
		serviceErr error
		call       func(h *UserHandler) apiFunc
		req        func() *http.Request
		wantStatus int
		wantCode   string
	}{
		{
			name:       "profile not found",
			serviceErr: fmt.Errorf("%w: no rows", users.ErrorGetUserProfile),
			call:       func(h *UserHandler) apiFunc { return h.GetUserProfile },
			req:        func() *http.Request { return authedRequest(http.MethodGet, "/api/users/bob", "") },
			wantStatus: http.StatusNotFound,
			wantCode:   "user_not_found",
		},
		{
			name:       "profile internal error",
			serviceErr: errors.New("db down"),
			call:       func(h *UserHandler) apiFunc { return h.GetUserProfile },
			req:        func() *http.Request { return authedRequest(http.MethodGet, "/api/users/bob", "") },
			wantStatus: http.StatusInternalServerError,
			wantCode:   "internal_error",
		},
		{
			name:       "photos invalid limit",
			call:       func(h *UserHandler) apiFunc { return h.GetUserPhotos },
			req:        func() *http.Request { return authedRequest(http.MethodGet, "/api/users/bob/photos?limit=0", "") },
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_limit",
		},
		{
			name:       "photos invalid cursor",
			serviceErr: fmt.Errorf("%w: bad json", users.ErrorInvalidCursor),
			call:       func(h *UserHandler) apiFunc { return h.GetUserPhotos },
			req:        func() *http.Request { return authedRequest(http.MethodGet, "/api/users/bob/photos?cursor=x", "") },
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_cursor",
		},
		{
			name:       "photo forbidden",
			serviceErr: users.ErrorForbiddenPhotoAccess,
			call:       func(h *UserHandler) apiFunc { return h.GetUserPhotoByID },
			req: func() *http.Request {
				r := authedRequest(http.MethodGet, "/api/users/bob/photos/"+photoID, "")
				r.SetPathValue("id", photoID)
				return r
			},
			wantStatus: http.StatusForbidden,
			wantCode:   "photo_forbidden",
		},
		{
			name:       "photo not found",
			serviceErr: fmt.Errorf("%w: no rows", users.ErrorNotFoundPhotoID),
			call:       func(h *UserHandler) apiFunc { return h.GetUserPhotoByID },
			req: func() *http.Request {
				r := authedRequest(http.MethodGet, "/api/users/bob/photos/"+photoID, "")
				r.SetPathValue("id", photoID)
				return r
			},
			wantStatus: http.StatusNotFound,
			wantCode:   "photo_not_found",
		},
		{
			name: "photo malformed id",
			call: func(h *UserHandler) apiFunc { return h.GetUserPhotoByID },
			req: func() *http.Request {
				r := authedRequest(http.MethodGet, "/api/users/bob/photos/nope", "")
				r.SetPathValue("id", "nope")
				return r
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "malformed_id",
		},
		{
			name: "profile update malformed json",
			call: func(h *UserHandler) apiFunc { return h.UpdateMyProfile },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/profile", "{")
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "malformed_json",
		},
		{
			name: "profile update invalid visibility",
			call: func(h *UserHandler) apiFunc { return h.UpdateMyProfile },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/profile", `{"displayName":"Alice","visibility":"friends"}`)
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_visibility",
		},
		{
			name:       "profile update display name length",
			serviceErr: auth.ErrDisplayNameLength,
			call:       func(h *UserHandler) apiFunc { return h.UpdateMyProfile },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/profile", `{"displayName":"Al","visibility":"public"}`)
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_display_name",
		},
		{
			name:       "profile update about length",
			serviceErr: users.ErrorInvalidAboutLength,
			call:       func(h *UserHandler) apiFunc { return h.UpdateMyProfile },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/profile", `{"displayName":"Alice","visibility":"public"}`)
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_about",
		},
		{
			name:       "username invalid",
			serviceErr: fmt.Errorf("%w: %w", users.ErrorNewUsernameInvalid, auth.ErrUsernameInvalid),
			call:       func(h *UserHandler) apiFunc { return h.UpdateMyUsername },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/username", `{"newUsername":"a b"}`)
			},
			wantStatus: http.StatusBadRequest,
			wantCode:   "invalid_username",
		},
		{
			name:       "username reserved",
			serviceErr: fmt.Errorf("%w: %w", users.ErrorNewUsernameInvalid, auth.ErrUsernameUnavailable),
			call:       func(h *UserHandler) apiFunc { return h.UpdateMyUsername },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/username", `{"newUsername":"admin"}`)
			},
			wantStatus: http.StatusConflict,
			wantCode:   "username_taken",
		},
		{
			name:       "username taken",
			serviceErr: users.ErrorNewUsernameTaken,
			call:       func(h *UserHandler) apiFunc { return h.UpdateMyUsername },
			req: func() *http.Request {
				return authedRequest(http.MethodPut, "/api/users/me/username", `{"newUsername":"bob"}`)
			},
			wantStatus: http.StatusConflict,
			wantCode:   "username_taken",
		},
		{
			name: "no session",
			call: func(h *UserHandler) apiFunc { return h.GetUserProfile },
			req: func() *http.Request {
				return httptest.NewRequest(http.MethodGet, "/api/users/bob", nil)
			},
			wantStatus: http.StatusUnauthorized,
			wantCode:   "unauthorized",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &UserHandler{userService: &fakeUserService{err: tt.serviceErr}}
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
