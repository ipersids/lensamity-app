package apierr

import (
	"encoding/json"
	"log/slog"
	"net/http"
)

type Error struct {
	Status  int
	Code    string
	Message string
}

func New(status int, code, message string) *Error {
	return &Error{Status: status, Code: code, Message: message}
}

func (e *Error) Error() string {
	return e.Code + ": " + e.Message
}

var (
	Unauthorized  = New(http.StatusUnauthorized, "unauthorized", "Authentication required.")
	MalformedJSON = New(http.StatusBadRequest, "malformed_json", "Request body is not valid JSON.")
	MalformedID   = New(http.StatusBadRequest, "malformed_id", "Malformed ID.")
	BodyTooLarge  = New(http.StatusRequestEntityTooLarge, "body_too_large", "Request body is too large.")
	Internal      = New(http.StatusInternalServerError, "internal_error", "Something went wrong.")
	Timeout       = New(http.StatusGatewayTimeout, "timeout", "The request took too long.")
)

type responseBody struct {
	Error errorBody `json:"error"`
}

type errorBody struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func Write(w http.ResponseWriter, e *Error) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(e.Status)

	if err := json.NewEncoder(w).Encode(responseBody{Error: errorBody{Code: e.Code, Message: e.Message}}); err != nil {
		slog.Error("failed to encode error response", "error", err)
	}
}
