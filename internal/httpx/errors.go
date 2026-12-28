// Package httpx provides bounded JSON request handling and safe HTTP errors.
package httpx

import (
	"encoding/json"
	"net/http"
)

type Problem uint8

const (
	InvalidRequest Problem = iota + 1
	RequestTooLarge
	UnsupportedMediaType
	NotFound
	MethodNotAllowed
	InternalFailure
	IncompatibleProtocol
)

type publicError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (problem Problem) response() (int, publicError) {
	switch problem {
	case InvalidRequest:
		return http.StatusBadRequest, publicError{"invalid_request", "Invalid request."}
	case RequestTooLarge:
		return http.StatusRequestEntityTooLarge, publicError{"request_too_large", "Request body is too large."}
	case UnsupportedMediaType:
		return http.StatusUnsupportedMediaType, publicError{"unsupported_media_type", "Expected application/json."}
	case NotFound:
		return http.StatusNotFound, publicError{"not_found", "Resource not found."}
	case MethodNotAllowed:
		return http.StatusMethodNotAllowed, publicError{"method_not_allowed", "Method not allowed."}
	case IncompatibleProtocol:
		return http.StatusBadRequest, publicError{"incompatible_protocol", "Incompatible gameplay protocol."}
	default:
		return http.StatusInternalServerError, publicError{"internal_error", "Internal server error."}
	}
}

// WriteError serializes only the predefined public code and message.
func WriteError(w http.ResponseWriter, problem Problem) {
	status, detail := problem.response()
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(struct {
		Error publicError `json:"error"`
	}{Error: detail})
}
