// AI-generated: request helpers that fail with apierr errors.

package handler

import (
	"encoding/json"
	"errors"
	"io"
	"lensamity/internal/apierr"
	"lensamity/internal/middleware"
	"log/slog"
	"net/http"

	"github.com/google/uuid"
)

func userIDFrom(r *http.Request) (uuid.UUID, error) {
	id, ok := r.Context().Value(middleware.UserIDKey).(uuid.UUID)
	if !ok {
		return uuid.Nil, apierr.Unauthorized
	}
	return id, nil
}

func usernameFrom(r *http.Request) (string, error) {
	username, ok := r.Context().Value(middleware.UsernameKey).(string)
	if !ok {
		return "", apierr.Unauthorized
	}
	return username, nil
}

func pathID(r *http.Request, name string) (uuid.UUID, error) {
	id, err := uuid.Parse(r.PathValue(name))
	if err != nil {
		return uuid.Nil, apierr.MalformedID
	}
	return id, nil
}

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	r.Body = http.MaxBytesReader(w, r.Body, maxAuthBodyBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(dst); err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return apierr.BodyTooLarge
		}
		return apierr.MalformedJSON
	}
	if decoder.Decode(&struct{}{}) != io.EOF {
		return apierr.MalformedJSON
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(body); err != nil {
		slog.Error("failed to encode response", "error", err)
	}
}
