package handler

import (
	"context"
	"errors"
	"lensamity/internal/auth"
	"lensamity/internal/middleware"
	"lensamity/internal/users"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
)

type userService interface {
	GetUserProfile(ctx context.Context, username string) (*users.GetUserProfileResult, error)
	GetUserPhotos(ctx context.Context, p users.GetUserPhotosParams) (*users.GetUserPhotosResult, error)
	GetUserPhotoByID(ctx context.Context, p users.GetUserPhotoByIDParams) (*users.GetUserPhotoByIDResult, error)
	UpdateProfile(ctx context.Context, p users.UpdateProfileParams) error
	UpdateUsername(ctx context.Context, p users.UpdateUsernameParams) (string, error)
	DeleteProfile(ctx context.Context, userID uuid.UUID) error
}

type UserHandler struct {
	userService userService
}

func NewUserHandler(userService *users.UserService) (*UserHandler, error) {
	if userService == nil {
		return nil, errors.New("handler: nil user service")
	}

	return &UserHandler{
		userService: userService,
	}, nil
}

func userError(err error) error {
	switch {
	case errors.Is(err, users.ErrorGetUserProfile):
		return errUserNotFound
	case errors.Is(err, users.ErrorForbiddenPhotoAccess):
		return errPhotoForbidden
	case errors.Is(err, users.ErrorNotFoundPhotoID):
		return errPhotoNotFound
	case errors.Is(err, users.ErrorInvalidCursor):
		return errInvalidCursor
	case errors.Is(err, auth.ErrDisplayNameLength):
		return errInvalidDisplayName
	case errors.Is(err, users.ErrorInvalidAboutLength):
		return errInvalidAbout
	case errors.Is(err, auth.ErrUsernameUnavailable), errors.Is(err, users.ErrorNewUsernameTaken):
		return errUsernameTaken
	case errors.Is(err, users.ErrorNewUsernameInvalid):
		return errInvalidUsername
	default:
		return err
	}
}

type AvatarResponse struct {
	URL    string      `json:"url"`
	Method string      `json:"method"`
	Header http.Header `json:"header"`
}

type GetUserProfileResponse struct {
	Username      string          `json:"username"`
	DisplayName   string          `json:"displayName"`
	PhotoCount    int64           `json:"photoCount"`
	CanEdit       bool            `json:"canEdit"`
	CanViewPhotos bool            `json:"canViewPhotos"`
	Visibility    string          `json:"visibility"`
	JoinedAt      time.Time       `json:"joinedAt"`
	Avatar        *AvatarResponse `json:"avatar,omitempty"`
	About         string          `json:"about,omitempty"`
}

func (h *UserHandler) GetUserProfile(w http.ResponseWriter, r *http.Request) error {
	viewerID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.userService.GetUserProfile(ctx, r.PathValue("username"))
	if err != nil {
		return userError(err)
	}

	profile := GetUserProfileResponse{
		Username:      user.Username,
		DisplayName:   user.DisplayName,
		About:         user.About,
		PhotoCount:    user.PhotoCount,
		CanEdit:       user.ID == viewerID,
		CanViewPhotos: user.Visibility == "public" || user.ID == viewerID,
		Visibility:    user.Visibility,
		JoinedAt:      user.JoinedAt,
	}

	if user.AvatarPresignedRequest != nil {
		profile.Avatar = &AvatarResponse{
			Method: user.AvatarPresignedRequest.Method,
			URL:    user.AvatarPresignedRequest.URL,
			Header: user.AvatarPresignedRequest.SignedHeader,
		}
	}

	writeJSON(w, http.StatusOK, profile)
	return nil
}

type GetUserPhotosResponse struct {
	CanEdit       bool          `json:"canEdit"`
	CanViewPhotos bool          `json:"canViewPhotos"`
	PhotoCount    int           `json:"photoCount"`
	Items         []users.Photo `json:"items"`
	NextCursor    string        `json:"nextCursor,omitempty"`
}

func (h *UserHandler) GetUserPhotos(w http.ResponseWriter, r *http.Request) error {
	query := r.URL.Query()

	limit := int32(24)
	if rawLimit := query.Get("limit"); rawLimit != "" {
		parsedLimit, err := strconv.ParseInt(rawLimit, 10, 32)
		if err != nil || parsedLimit < 1 {
			return errInvalidLimit
		}
		limit = int32(min(parsedLimit, 100))
	}

	viewerID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	photos, err := h.userService.GetUserPhotos(ctx, users.GetUserPhotosParams{
		ViewerID:      viewerID,
		OwnerUsername: r.PathValue("username"),
		Limit:         limit,
		Cursor:        query.Get("cursor"),
	})
	if err != nil {
		return userError(err)
	}

	writeJSON(w, http.StatusOK, GetUserPhotosResponse{
		PhotoCount:    len(photos.Items),
		Items:         photos.Items,
		CanEdit:       photos.CanEdit,
		CanViewPhotos: photos.CanViewPhotos,
		NextCursor:    photos.NextCursor,
	})
	return nil
}

type GetUserPhotoByIDResponse struct {
	Photo           users.Photo `json:"photo"`
	PreviousPhotoID *uuid.UUID  `json:"previousPhotoID,omitempty"`
	NextPhotoID     *uuid.UUID  `json:"nextPhotoID,omitempty"`
}

func (h *UserHandler) GetUserPhotoByID(w http.ResponseWriter, r *http.Request) error {
	photoID, err := pathID(r, "id")
	if err != nil {
		return err
	}

	viewerID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	res, err := h.userService.GetUserPhotoByID(ctx, users.GetUserPhotoByIDParams{
		OwnerUsername: r.PathValue("username"),
		ViewerID:      viewerID,
		PhotoID:       photoID,
	})
	if err != nil {
		return userError(err)
	}

	body := GetUserPhotoByIDResponse{Photo: res.Photo}
	if res.NextPhotoID != uuid.Nil {
		body.NextPhotoID = &res.NextPhotoID
	}
	if res.PreviousPhotoId != uuid.Nil {
		body.PreviousPhotoID = &res.PreviousPhotoId
	}

	writeJSON(w, http.StatusOK, body)
	return nil
}

type UpdateMyProfileRequest struct {
	DisplayName string `json:"displayName"`
	About       string `json:"about"`
	Visibility  string `json:"visibility"`
}

func (h *UserHandler) UpdateMyProfile(w http.ResponseWriter, r *http.Request) error {
	var req UpdateMyProfileRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.DisplayName == "" {
		return errInvalidDisplayName
	}

	if req.Visibility != "public" && req.Visibility != "private" {
		return errInvalidVisibility
	}

	ownerID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.userService.UpdateProfile(ctx, users.UpdateProfileParams{
		OwnerID:     ownerID,
		DisplayName: req.DisplayName,
		About:       req.About,
		Visibility:  req.Visibility,
	}); err != nil {
		return userError(err)
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

type UpdateMyUsernameRequest struct {
	NewUsername string `json:"newUsername"`
}

type UpdateMyUsernameResponse struct {
	UpdatedUsername string `json:"updatedUsername"`
}

func (h *UserHandler) UpdateMyUsername(w http.ResponseWriter, r *http.Request) error {
	var req UpdateMyUsernameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if strings.TrimSpace(req.NewUsername) == "" {
		return errInvalidUsername
	}

	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	username, err := usernameFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	updatedUsername, err := h.userService.UpdateUsername(ctx, users.UpdateUsernameParams{
		UserID:      userID,
		Username:    username,
		NewUsername: req.NewUsername,
	})
	if err != nil {
		return userError(err)
	}

	writeJSON(w, http.StatusOK, UpdateMyUsernameResponse{UpdatedUsername: updatedUsername})
	return nil
}

func (h *UserHandler) DeleteMyProfile(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.userService.DeleteProfile(ctx, userID); err != nil {
		return err
	}

	middleware.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}
