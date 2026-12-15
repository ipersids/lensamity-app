package handler

import (
	"context"
	"errors"
	"lensamity/internal/apierr"
	"lensamity/internal/auth"
	"lensamity/internal/middleware"
	"net/http"
	"reflect"
	"time"

	"github.com/google/uuid"
)

type authService interface {
	Signup(context.Context, string, string, string) (*auth.SignupResponse, error)
	Login(context.Context, string, string) (*auth.LoginResult, error)
	Logout(context.Context, string) error
	LogoutAll(context.Context, uuid.UUID) error
	UpdatePassword(context.Context, auth.UpdatePasswordParams) (*auth.UpdatePasswordResult, error)
	SessionOwner(ctx context.Context, userID uuid.UUID) (*auth.SessionOwnerResult, error)
	UsernameExists(ctx context.Context, username string) (bool, error)
}

type AuthHandler struct {
	authService authService
}

func NewAuthHandler(service authService) (*AuthHandler, error) {
	if service == nil {
		return nil, errors.New("handler: nil auth service")
	}
	v := reflect.ValueOf(service)
	if v.Kind() == reflect.Ptr && v.IsNil() {
		return nil, errors.New("handler: nil auth service")
	}

	return &AuthHandler{
		authService: service,
	}, nil
}

type SignupRequest struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
	Password    string `json:"password"`
}

type SignupResponse struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

func (h *AuthHandler) Signup(w http.ResponseWriter, r *http.Request) error {
	var req SignupRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.Username == "" || req.Password == "" {
		return errMissingCredentials
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.authService.Signup(ctx, req.Username, req.DisplayName, req.Password)
	if err != nil {
		return signupError(err)
	}

	writeJSON(w, http.StatusCreated, SignupResponse{Username: user.UsernameKey, DisplayName: user.UsernameDisplay})
	return nil
}

type LoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) error {
	var req LoginRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.Username == "" || req.Password == "" {
		return errMissingCredentials
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	user, err := h.authService.Login(ctx, req.Username, req.Password)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return errInvalidCredentials
		}
		return err
	}

	middleware.SetSessionCookie(w, user.CookieToken, user.CookieExpiredAt)
	writeJSON(w, http.StatusOK, LoginResponse{
		Username:    user.Username,
		DisplayName: user.DisplayName,
	})
	return nil
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) error {
	cookie, err := r.Cookie(middleware.SessionCookieName)
	if errors.Is(err, http.ErrNoCookie) {
		middleware.ClearSessionCookie(w)
		w.WriteHeader(http.StatusNoContent)
		return nil
	}
	if err != nil {
		middleware.ClearSessionCookie(w)
		return errInvalidCookie
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.authService.Logout(ctx, cookie.Value); err != nil {
		return err
	}

	middleware.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *AuthHandler) LogoutAll(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	if err := h.authService.LogoutAll(ctx, userID); err != nil {
		return err
	}

	middleware.ClearSessionCookie(w)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type UpdateMyPasswordRequest struct {
	OldPassword string `json:"oldPassword"`
	NewPassword string `json:"newPassword"`
	RevokeAll   bool   `json:"revokeAll"`
}

func (h *AuthHandler) UpdateMyPassword(w http.ResponseWriter, r *http.Request) error {
	var req UpdateMyPasswordRequest
	if err := decodeJSON(w, r, &req); err != nil {
		return err
	}

	if req.NewPassword == "" || req.OldPassword == "" {
		return errMissingPasswords
	}

	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	username, err := usernameFrom(r)
	if err != nil {
		return err
	}

	cookie, err := r.Cookie(middleware.SessionCookieName)
	if err != nil {
		middleware.ClearSessionCookie(w)
		return apierr.Unauthorized
	}

	ctx, cancel := context.WithTimeout(r.Context(), 5*time.Second)
	defer cancel()

	result, err := h.authService.UpdatePassword(ctx, auth.UpdatePasswordParams{
		UserID:              userID,
		Username:            username,
		CurrentPassword:     req.OldPassword,
		NewPassword:         req.NewPassword,
		CurrentSessionToken: cookie.Value,
		RevokeAll:           req.RevokeAll,
	})
	if err != nil {
		if errors.Is(err, auth.ErrInvalidSession) {
			middleware.ClearSessionCookie(w)
			return apierr.Unauthorized
		}
		return updatePasswordError(err)
	}

	middleware.SetSessionCookie(w, result.CookieToken, result.CookieExpiredAt)
	w.WriteHeader(http.StatusNoContent)
	return nil
}

type SessionResponse struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

func (h *AuthHandler) Session(w http.ResponseWriter, r *http.Request) error {
	userID, err := userIDFrom(r)
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(r.Context(), time.Second)
	defer cancel()

	user, err := h.authService.SessionOwner(ctx, userID)
	if err != nil {
		if errors.Is(err, auth.ErrInvalidCredentials) {
			return apierr.Unauthorized
		}
		return err
	}

	writeJSON(w, http.StatusOK, SessionResponse{Username: user.UsernameKey, DisplayName: user.UsernameDisplay})
	return nil
}

type UsernameAvailabilityResponse struct {
	Available       bool   `json:"isAvailable"`
	ValidationError string `json:"validationError,omitempty"`
}

func (h *AuthHandler) UsernameAvailability(w http.ResponseWriter, r *http.Request) error {
	username := r.URL.Query().Get("username")
	if username == "" {
		return errMissingUsernameParam
	}

	ctx, cancel := context.WithTimeout(r.Context(), 1*time.Second)
	defer cancel()

	isAvailable, err := h.authService.UsernameExists(ctx, username)
	response := UsernameAvailabilityResponse{Available: isAvailable}
	if err != nil {
		if !errors.Is(err, auth.ErrUsernameValidationFailed) {
			return err
		}
		response.ValidationError = errInvalidUsername.Message
	}

	writeJSON(w, http.StatusOK, response)
	return nil
}

var passwordRules = []struct {
	err     error
	message string
}{
	{auth.ErrPasswordTooShort, "Password must be at least 15 characters."},
	{auth.ErrPasswordTooLong, "Password must be at most 128 characters."},
	{auth.ErrPasswordInvalidChars, "Password contains invalid characters."},
	{auth.ErrPasswordTooWeak, "Password is too weak and easy to guess."},
	{auth.ErrPasswordBreached, "This password appeared in a data breach. Choose a different one."},
	{auth.ErrPasswordUnchanged, "New password must be different from the current one."},
}

func passwordError(code string, err error) error {
	for _, rule := range passwordRules {
		if errors.Is(err, rule.err) {
			return apierr.New(http.StatusBadRequest, code, rule.message)
		}
	}
	return err
}

func signupError(err error) error {
	switch {
	case errors.Is(err, auth.ErrUsernameUnavailable):
		return errUsernameTaken
	case errors.Is(err, auth.ErrUsernameInvalid):
		return errInvalidUsername
	case errors.Is(err, auth.ErrDisplayNameLength):
		return errInvalidDisplayName
	default:
		return passwordError("invalid_password", err)
	}
}

func updatePasswordError(err error) error {
	switch {
	case errors.Is(err, auth.ErrInvalidCredentials):
		return errInvalidOldPassword
	case errors.Is(err, auth.ErrPasswordChanged):
		return errPasswordChanged
	case errors.Is(err, auth.ErrNewPasswordValidation):
		return passwordError("invalid_new_password", err)
	default:
		return err
	}
}
