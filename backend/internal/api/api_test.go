package api

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatusCode(t *testing.T) {
	cases := []struct {
		err  error
		want int
	}{
		{NewError(ErrorTypeValidation, "x"), http.StatusBadRequest},
		{NewError(ErrorTypeNotFound, "x"), http.StatusNotFound},
		{NewError(ErrorTypeConflict, "x"), http.StatusConflict},
		{NewError(ErrorTypeUnauthorized, "x"), http.StatusUnauthorized},
		{NewError(ErrorTypeForbidden, "x"), http.StatusForbidden},
		{NewError(ErrorTypeInternal, "x"), http.StatusInternalServerError},
		{NewError(ErrorTypeUpstream, "x"), http.StatusBadGateway},
		{fmt.Errorf("wrapped: %w", NewError(ErrorTypeConflict, "x")), http.StatusConflict},
		{errors.New("plain"), http.StatusInternalServerError},
	}
	for _, c := range cases {
		if got := StatusCode(c.err); got != c.want {
			t.Errorf("StatusCode(%v) = %d, want %d", c.err, got, c.want)
		}
	}
}

func TestWriteAppErrorEnvelope(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteAppError(rec, NewError(ErrorTypeNotFound, "campaign not found"))
	if rec.Code != http.StatusNotFound || strings.TrimSpace(rec.Body.String()) != `{"error":{"message":"campaign not found"}}` {
		t.Fatalf("got %d %q", rec.Code, rec.Body.String())
	}
}

func TestWriteAppErrorHidesInternalDetail(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteAppError(rec, errors.New("open C:\\secret: denied"))
	if strings.Contains(rec.Body.String(), "secret") {
		t.Fatalf("leaked internal error: %q", rec.Body.String())
	}
}

func TestLegacyWriters(t *testing.T) {
	rec := httptest.NewRecorder()
	WriteLegacyJSON(rec, http.StatusOK, "Campaign successfully created")
	if rec.Body.String() != "\"Campaign successfully created\"\n" || rec.Header().Get("Content-Type") != "application/json" {
		t.Fatalf("legacy json: %q", rec.Body.String())
	}

	rec = httptest.NewRecorder()
	WriteLegacyError(rec, NewError(ErrorTypeValidation, "Failed to parse names"))
	if rec.Code != http.StatusBadRequest || rec.Body.String() != "Failed to parse names\n" {
		t.Fatalf("legacy error: %d %q", rec.Code, rec.Body.String())
	}
}
