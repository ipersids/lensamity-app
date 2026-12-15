package handler

import (
	"lensamity/internal/apierr"
	"net/http"
)

var (
	errUserNotFound       = apierr.New(http.StatusNotFound, "user_not_found", "User not found.")
	errPhotoForbidden     = apierr.New(http.StatusForbidden, "photo_forbidden", "Photo is private or unavailable to view.")
	errPhotoNotFound      = apierr.New(http.StatusNotFound, "photo_not_found", "Photo not found.")
	errInvalidLimit       = apierr.New(http.StatusBadRequest, "invalid_limit", "Limit must be a positive number.")
	errInvalidCursor      = apierr.New(http.StatusBadRequest, "invalid_cursor", "Invalid page cursor.")
	errInvalidDisplayName = apierr.New(http.StatusBadRequest, "invalid_display_name", "Display name must be 3-32 characters.")
	errInvalidAbout       = apierr.New(http.StatusBadRequest, "invalid_about", "About must be 300 characters or fewer.")
	errInvalidVisibility  = apierr.New(http.StatusBadRequest, "invalid_visibility", "Visibility must be public or private.")
	errInvalidUsername    = apierr.New(http.StatusBadRequest, "invalid_username", "Username must be 3-32 characters and only contain letters, numbers, underscores, or hyphens.")
	errUsernameTaken      = apierr.New(http.StatusConflict, "username_taken", "Username is not available.")

	errInvalidPhotoUpload   = apierr.New(http.StatusBadRequest, "invalid_upload_intent", "Date, contentType and a positive size are required.")
	errInvalidAvatarUpload  = apierr.New(http.StatusBadRequest, "invalid_upload_intent", "ContentType and a positive size are required.")
	errInvalidDate          = apierr.New(http.StatusBadRequest, "invalid_date", "Date must use DD-MM-YYYY format.")
	errDateOutOfRange       = apierr.New(http.StatusBadRequest, "date_out_of_range", "Date must be within the last 7 days including today.")
	errPhotoAlreadyExists   = apierr.New(http.StatusConflict, "photo_already_exists", "A photo already exists for this date.")
	errUnsupportedFileType  = apierr.New(http.StatusUnsupportedMediaType, "unsupported_file_type", "Unsupported file type.")
	errPhotoTooLarge        = apierr.New(http.StatusRequestEntityTooLarge, "file_too_large", "File must be 10 MiB or smaller.")
	errAvatarTooLarge       = apierr.New(http.StatusRequestEntityTooLarge, "file_too_large", "Avatar must be 1 MiB or smaller.")
	errUploadNotFound       = apierr.New(http.StatusNotFound, "upload_not_found", "Uploaded object not found.")
	errAvatarUploadNotFound = apierr.New(http.StatusNotFound, "avatar_upload_not_found", "Avatar upload not found or expired.")
	errInvalidImage         = apierr.New(http.StatusUnprocessableEntity, "invalid_image", "Uploaded file is not a valid image.")
	errImageDimensions      = apierr.New(http.StatusUnprocessableEntity, "image_dimensions_exceeded", "Avatar dimensions must not exceed 4096 pixels.")
	errImagePixelCount      = apierr.New(http.StatusUnprocessableEntity, "image_pixel_count_exceeded", "Avatar must not exceed 16 megapixels.")
	errImageAspectRatio     = apierr.New(http.StatusUnprocessableEntity, "image_aspect_ratio_exceeded", "Avatar aspect ratio must not exceed 3:1.")

	errMissingCredentials   = apierr.New(http.StatusBadRequest, "missing_fields", "Username and password are required.")
	errMissingPasswords     = apierr.New(http.StatusBadRequest, "missing_fields", "Current and new password are required.")
	errMissingUsernameParam = apierr.New(http.StatusBadRequest, "missing_fields", "Username parameter is required.")
	errInvalidCredentials   = apierr.New(http.StatusUnauthorized, "invalid_credentials", "Wrong username or password.")
	errInvalidCookie        = apierr.New(http.StatusBadRequest, "invalid_cookie", "Invalid session cookie.")
	errInvalidOldPassword   = apierr.New(http.StatusBadRequest, "invalid_old_password", "Current password is incorrect. Check for typos and try again.")
	errPasswordChanged      = apierr.New(http.StatusConflict, "password_changed", "Password was changed in another session. Enter your current password and try again.")
)
