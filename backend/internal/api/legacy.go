package api

import (
	"encoding/json"
	"net/http"
)

// Legacy writers reproduce the pre-refactor responses: a bare JSON value on
// success and a plain-text body (as http.Error writes it) on failure. Every
// route listed in docs/refactor/api-contract.md uses these until the frontend
// moves to the envelope.

func WriteLegacyJSON(w http.ResponseWriter, statusCode int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(value)
}

func WriteLegacyError(w http.ResponseWriter, err error) {
	http.Error(w, PublicMessage(err), StatusCode(err))
}
