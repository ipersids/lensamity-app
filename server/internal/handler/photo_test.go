// AI-generated: tests for photo handler error responses.

package handler

import (
	"context"
	"errors"
	"lensamity/internal/uploads"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
)

type fakePhotoService struct {
	photoService
	err error
}

func (f *fakePhotoService) UploadPhotoIntent(context.Context, uploads.UploadPhotoIntentParams) (*uploads.UploadPhotoIntentResult, error) {
	return nil, f.err
}

func (f *fakePhotoService) UploadPhotoComplete(context.Context, uploads.UploadPhotoCompleteParams) error {
	return f.err
}

func (f *fakePhotoService) DeletePhoto(context.Context, uploads.DeletePhotoParams) error {
	return f.err
}

func (f *fakePhotoService) UploadAvatarComplete(context.Context, uploads.UploadAvatarCompleteParams) error {
	return f.err
}

func TestPhotoHandlerErrors(t *testing.T) {
	id := uuid.New().String()
	withID := func(method, target string) func() *http.Request {
		return func() *http.Request {
			r := authedRequest(method, target, "")
			r.SetPathValue("id", id)
			return r
		}
	}
	intent := func(body string) func() *http.Request {
		return func() *http.Request { return authedRequest(http.MethodPost, "/api/photos/upload", body) }
	}
	validIntent := `{"date":"06-12-2026","contentType":"image/jpeg","size":100}`

	tests := []struct {
		name       string
		serviceErr error
		call       func(h *PhotoHandler) apiFunc
		req        func() *http.Request
		wantStatus int
		wantCode   string
	}{
		{"intent missing fields", nil, func(h *PhotoHandler) apiFunc { return h.UploadIntent }, intent(`{"date":"06-12-2026"}`), http.StatusBadRequest, "invalid_upload_intent"},
		{"intent bad date", nil, func(h *PhotoHandler) apiFunc { return h.UploadIntent }, intent(`{"date":"2026-12-06","contentType":"image/jpeg","size":100}`), http.StatusBadRequest, "invalid_date"},
		{"intent duplicate date", uploads.ErrPhotoAlreadyExists, func(h *PhotoHandler) apiFunc { return h.UploadIntent }, intent(validIntent), http.StatusConflict, "photo_already_exists"},
		{"intent unsupported type", uploads.ErrUnsupportedFileType, func(h *PhotoHandler) apiFunc { return h.UploadIntent }, intent(validIntent), http.StatusUnsupportedMediaType, "unsupported_file_type"},
		{"intent internal", errors.New("db down"), func(h *PhotoHandler) apiFunc { return h.UploadIntent }, intent(validIntent), http.StatusInternalServerError, "internal_error"},
		{"complete not found", uploads.ErrPhotoNotFound, func(h *PhotoHandler) apiFunc { return h.UploadComplete }, withID(http.MethodPost, "/api/photos/x/complete"), http.StatusNotFound, "photo_not_found"},
		{"delete not found", uploads.ErrPhotoNotFound, func(h *PhotoHandler) apiFunc { return h.Delete }, withID(http.MethodDelete, "/api/photos/x"), http.StatusNotFound, "photo_not_found"},
		{"avatar too large", uploads.ErrFileTooLarge, func(h *PhotoHandler) apiFunc { return h.UploadAvatarComplete }, withID(http.MethodPost, "/api/users/me/avatar/uploads/x/complete"), http.StatusRequestEntityTooLarge, "file_too_large"},
		{"avatar invalid image", uploads.ErrInvalidImage, func(h *PhotoHandler) apiFunc { return h.UploadAvatarComplete }, withID(http.MethodPost, "/api/users/me/avatar/uploads/x/complete"), http.StatusUnprocessableEntity, "invalid_image"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			h := &PhotoHandler{photoService: &fakePhotoService{err: tt.serviceErr}}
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
