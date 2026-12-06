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

	errInvalidPhotoUpload   = apierr.New(http.StatusBadRequest, "invalid_upload_intent", "date, contentType and a positive size are required")
	errInvalidAvatarUpload  = apierr.New(http.StatusBadRequest, "invalid_upload_intent", "contentType and a positive size are required")
	errInvalidDate          = apierr.New(http.StatusBadRequest, "invalid_date", "date must use DD-MM-YYYY format")
	errDateOutOfRange       = apierr.New(http.StatusBadRequest, "date_out_of_range", "date must be within the last 7 days including today")
	errPhotoAlreadyExists   = apierr.New(http.StatusConflict, "photo_already_exists", "a photo already exists for this date")
	errUnsupportedFileType  = apierr.New(http.StatusUnsupportedMediaType, "unsupported_file_type", "unsupported file type")
	errPhotoTooLarge        = apierr.New(http.StatusRequestEntityTooLarge, "file_too_large", "file must be 10 MiB or smaller")
	errAvatarTooLarge       = apierr.New(http.StatusRequestEntityTooLarge, "file_too_large", "avatar must be 1 MiB or smaller")
	errUploadNotFound       = apierr.New(http.StatusNotFound, "upload_not_found", "uploaded object not found")
	errAvatarUploadNotFound = apierr.New(http.StatusNotFound, "avatar_upload_not_found", "avatar upload not found or expired")
	errInvalidImage         = apierr.New(http.StatusUnprocessableEntity, "invalid_image", "uploaded file is not a valid image")
	errImageDimensions      = apierr.New(http.StatusUnprocessableEntity, "image_dimensions_exceeded", "avatar dimensions must not exceed 4096 pixels")
	errImagePixelCount      = apierr.New(http.StatusUnprocessableEntity, "image_pixel_count_exceeded", "avatar must not exceed 16 megapixels")
	errImageAspectRatio     = apierr.New(http.StatusUnprocessableEntity, "image_aspect_ratio_exceeded", "avatar aspect ratio must not exceed 3:1")

	errMissingCredentials   = apierr.New(http.StatusBadRequest, "missing_fields", "username and password are required")
	errMissingPasswords     = apierr.New(http.StatusBadRequest, "missing_fields", "current and new password are required")
	errMissingUsernameParam = apierr.New(http.StatusBadRequest, "missing_fields", "username parameter is required")
	errInvalidCredentials   = apierr.New(http.StatusUnauthorized, "invalid_credentials", "wrong username or password")
	errInvalidCookie        = apierr.New(http.StatusBadRequest, "invalid_cookie", "invalid session cookie")
	errInvalidOldPassword   = apierr.New(http.StatusBadRequest, "invalid_old_password", "current password is incorrect. Check for typos and try again.")
	errPasswordChanged      = apierr.New(http.StatusConflict, "password_changed", "password was changed in another session. Enter your current password and try again.")
)
