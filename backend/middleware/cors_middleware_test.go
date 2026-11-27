package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestCORSAllowsConfiguredCredentialedPreflight(t *testing.T) {
	handler := CORS([]string{"http://localhost:5500"}, http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("preflight should not reach the next handler")
	}))
	request := httptest.NewRequest(http.MethodOptions, "/api/login", nil)
	request.Header.Set("Origin", "http://localhost:5500")
	request.Header.Set("Access-Control-Request-Method", "POST")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusNoContent)
	}
	if response.Header().Get("Access-Control-Allow-Origin") != "http://localhost:5500" ||
		response.Header().Get("Access-Control-Allow-Credentials") != "true" {
		t.Fatalf("missing credentialed CORS headers: %#v", response.Header())
	}
}

func TestCORSRejectsUnconfiguredOrigin(t *testing.T) {
	handler := CORS([]string{"http://localhost:5500"}, http.NotFoundHandler())
	request := httptest.NewRequest(http.MethodPost, "/api/login", nil)
	request.Header.Set("Origin", "https://example.invalid")
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusForbidden {
		t.Fatalf("status = %d, want %d", response.Code, http.StatusForbidden)
	}
}
