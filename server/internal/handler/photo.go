package handler

import (
	"context"
	"errors"
	"lensamity/internal/uploads"
	"net/http"
	"reflect"
	"time"

	"github.com/google/uuid"
)

type photoService interface {
	UploadPhotoIntent(ctx context.Context, p uploads.UploadPhotoIntentParams) (*uploads.UploadPhotoIntentResult, error)
	UploadPhotoComplete(ctx context.Context, p uploads.UploadPhotoCompleteParams) error
	DeletePhoto(ctx context.Context, p uploads.DeletePhotoParams) error
	DeleteAvatar(ctx context.Context, userID uuid.UUID) error
	UploadAvatarIntent(ctx context.Context, p uploads.UploadAvatarIntentParams) (*uploads.UploadAvatarIntentResult, error)
	UploadAvatarComplete(ctx context.Context, p uploads.UploadAvatarCompleteParams) error
}

type PhotoHandler struct {
	photoService photoService
}

func NewPhotoHandler(service photoService) (*PhotoHandler, error) {
	if service == nil {
		return nil, errors.New("photo handler: nil photo service")
	}
	v := reflect.ValueOf(service)
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return nil, errors.New("photo handler: nil photo service")
	}

	return &PhotoHandler{
		photoService: service,
	}, nil
}

type UploadIntentRequest struct {
	Date        string `json:"date"`
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
	Title       string `json:"title"`
	Description string `json:"description"`
}

type UploadResponseBody struct {
	PhotoID uuid.UUID         `json:"photoID"`
	URL     string            `json:"url"`
	Method  string            `json:"method"`
	Values  map[string]string `json:"formDataValues"`
}

func photoError(err error) error {
	switch {
	case errors.Is(err, uploads.ErrUnsupportedFileType):
		return errUnsupportedFileType
	case errors.Is(err, uploads.ErrFileTooLarge):
		return errPhotoTooLarge
	case errors.Is(err, uploads.ErrDateOutOfRange):
		return errDateOutOfRange
	case errors.Is(err, uploads.ErrPhotoAlreadyExists):
		return errPhotoAlreadyExists
	case errors.Is(err, uploads.ErrPhotoNotFound):
		return errPhotoNotFound
	case errors.Is(err, uploads.ErrUploadNotFound):
		return errUploadNotFound
	default:
		return err
	}
}

func avatarError(err error) error {
	switch {
	case errors.Is(err, uploads.ErrUnsupportedFileType):
		return errUnsupportedFileType
	case errors.Is(err, uploads.ErrFileTooLarge):
		return errAvatarTooLarge
	case errors.Is(err, uploads.ErrInvalidImage):
		return errInvalidImage
	case errors.Is(err, uploads.ErrImageDimensions):
		return errImageDimensions
	case errors.Is(err, uploads.ErrImageTooManyPixels):
		return errImagePixelCount
	case errors.Is(err, uploads.ErrImageAspectRatio):
		return errImageAspectRatio
	case errors.Is(err, uploads.ErrAvatarUploadNotFound):
		return errAvatarUploadNotFound
	case errors.Is(err, uploads.ErrUploadNotFound):
		return errUploadNotFound
	default:
		return err
	}
}

func (ph *PhotoHandler) UploadIntent(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	var req UploadIntentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.Date == "" || req.ContentType == "" || req.Size <= 0 {
		return errInvalidPhotoUpload
	}

	date, err := time.Parse("02-01-2006", req.Date)
	if err != nil {
		return errInvalidDate
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := ph.photoService.UploadPhotoIntent(ctx, uploads.UploadPhotoIntentParams{
		OwnerUserID: userID,
		PhotoDate:   date,
		ContentType: req.ContentType,
		Size:        req.Size,
		Title:       req.Title,
		Description: req.Description,
	})
	if err != nil {
		return photoError(err)
	}

	res.PresignedRequest.Values["Content-Type"] = req.ContentType

	writeJSON(w, http.StatusOK, UploadResponseBody{
		URL:     res.PresignedRequest.URL,
		Method:  "POST",
		PhotoID: res.PhotoID,
		Values:  res.PresignedRequest.Values,
	})
	return nil
}

func (ph *PhotoHandler) UploadComplete(w http.ResponseWriter, r *http.Request) error {
	photoID, err := pathID(r, "id")
	if err != nil {
		return err
	}

	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := ph.photoService.UploadPhotoComplete(ctx, uploads.UploadPhotoCompleteParams{ID: photoID, OwnerUserID: userID}); err != nil {
		return photoError(err)
	}

	w.WriteHeader(http.StatusOK)
	return nil
}

func (ph *PhotoHandler) Delete(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	photoID, err := pathID(r, "id")
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := ph.photoService.DeletePhoto(ctx, uploads.DeletePhotoParams{OwnerID: userID, PhotoID: photoID}); err != nil {
		return photoError(err)
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (ph *PhotoHandler) DeleteAvatar(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := ph.photoService.DeleteAvatar(ctx, userID); err != nil {
		return err
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

type UploadAvatarIntentRequest struct {
	ContentType string `json:"contentType"`
	Size        int64  `json:"size"`
}

type UploadAvatarResponseBody struct {
	UploadID uuid.UUID         `json:"uploadID"`
	URL      string            `json:"url"`
	Method   string            `json:"method"`
	Values   map[string]string `json:"formDataValues"`
}

func (ph *PhotoHandler) UploadAvatarIntent(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	var req UploadAvatarIntentRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.ContentType == "" || req.Size <= 0 {
		return errInvalidAvatarUpload
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := ph.photoService.UploadAvatarIntent(ctx, uploads.UploadAvatarIntentParams{
		OwnerUserID: userID,
		ContentType: req.ContentType,
		Size:        req.Size,
	})
	if err != nil {
		return avatarError(err)
	}

	res.PresignedRequest.Values["Content-Type"] = req.ContentType

	writeJSON(w, http.StatusOK, UploadAvatarResponseBody{
		UploadID: res.UploadID,
		URL:      res.PresignedRequest.URL,
		Method:   "POST",
		Values:   res.PresignedRequest.Values,
	})
	return nil
}

func (ph *PhotoHandler) UploadAvatarComplete(w http.ResponseWriter, r *http.Request) error {
	uploadID, err := pathID(r, "id")
	if err != nil {
		return err
	}

	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := ph.photoService.UploadAvatarComplete(ctx, uploads.UploadAvatarCompleteParams{ID: uploadID, OwnerUserID: userID}); err != nil {
		return avatarError(err)
	}

	w.WriteHeader(http.StatusOK)
	return nil
}
