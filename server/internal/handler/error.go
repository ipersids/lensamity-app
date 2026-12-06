// AI-generated: Handle adapter that turns handler errors into JSON responses.

package handler

import (
	"context"
	"errors"
	"lensamity/internal/apierr"
	"log/slog"
	"net/http"
)

type apiFunc func(w http.ResponseWriter, r *http.Request) error

func Handle(fn apiFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		err := fn(w, r)
		if err == nil {
			return
		}

		var apiErr *apierr.Error
		switch {
		case errors.As(err, &apiErr):
			level := slog.LevelWarn
			if apiErr.Status >= http.StatusInternalServerError {
				level = slog.LevelError
			}
			slog.Log(r.Context(), level, "request failed",
				"method", r.Method, "path", r.URL.Path, "status", apiErr.Status, "code", apiErr.Code)
			apierr.Write(w, apiErr)
		case errors.Is(err, context.Canceled):
			slog.Info("request canceled", "method", r.Method, "path", r.URL.Path, "error", err)
		case errors.Is(err, context.DeadlineExceeded):
			slog.Error("request timed out", "method", r.Method, "path", r.URL.Path, "error", err)
			apierr.Write(w, apierr.Timeout)
		default:
			slog.Error("request failed", "method", r.Method, "path", r.URL.Path, "error", err)
			apierr.Write(w, apierr.Internal)
		}
	}
}

func WriteError(w http.ResponseWriter, status int, code, message string) {
	if status >= 400 && status < 500 {
		slog.Warn("request failed", "status", status, "code", code)
	}
	apierr.Write(w, apierr.New(status, code, message))
}
