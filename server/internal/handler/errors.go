// AI-generated: API error codes returned by handlers. Keep in sync with docs/api.md.

package handler

import (
	"lensamity/internal/apierr"
	"net/http"
)

var (
	errUserNotFound       = apierr.New(http.StatusNotFound, "user_not_found", "user not found")
	errPhotoForbidden     = apierr.New(http.StatusForbidden, "photo_forbidden", "photo is private or unavailable to view")
	errPhotoNotFound      = apierr.New(http.StatusNotFound, "photo_not_found", "photo not found")
	errInvalidLimit       = apierr.New(http.StatusBadRequest, "invalid_limit", "limit must be a positive number")
	errInvalidCursor      = apierr.New(http.StatusBadRequest, "invalid_cursor", "invalid page cursor")
	errInvalidDisplayName = apierr.New(http.StatusBadRequest, "invalid_display_name", "display name must be 3-32 characters")
	errInvalidAbout       = apierr.New(http.StatusBadRequest, "invalid_about", "about must be 300 characters or fewer")
	errInvalidVisibility  = apierr.New(http.StatusBadRequest, "invalid_visibility", "visibility must be public or private")
	errInvalidUsername    = apierr.New(http.StatusBadRequest, "invalid_username", "username must be 3-32 characters and only contain letters, numbers, underscores, or hyphens")
	errUsernameTaken      = apierr.New(http.StatusConflict, "username_taken", "username is not available")
)
