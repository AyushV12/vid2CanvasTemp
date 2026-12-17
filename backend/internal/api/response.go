package api

import (
	"encoding/json"
	"net/http"
)

// The envelope format: {"data": …} on success, {"error": {"message": …}} on
// failure. New routes use it. Existing routes use the legacy writers in
// legacy.go because the frontend depends on their shapes.

type ErrorResponse struct {
	Message string `json:"message"`
}

type Response struct {
	Data  any            `json:"data,omitempty"`
	Error *ErrorResponse `json:"error,omitempty"`
}

func WriteJSON(w http.ResponseWriter, statusCode int, response Response) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

func WriteError(w http.ResponseWriter, statusCode int, message string) {
	WriteJSON(w, statusCode, Response{
		Error: &ErrorResponse{
			Message: message,
		},
	})
}

func WriteAppError(w http.ResponseWriter, err error) {
	WriteError(w, StatusCode(err), PublicMessage(err))
}
