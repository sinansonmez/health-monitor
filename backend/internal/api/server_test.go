package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCORSMiddlewareAllowsDeletePreflight(t *testing.T) {
	handler := corsMiddleware("http://192.168.1.59:7000", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	request := httptest.NewRequest(http.MethodOptions, "/api/exercises/2", nil)
	response := httptest.NewRecorder()

	handler.ServeHTTP(response, request)

	if response.Code != http.StatusNoContent {
		t.Fatalf("response.Code = %d, want %d", response.Code, http.StatusNoContent)
	}

	allowedMethods := response.Header().Get("Access-Control-Allow-Methods")
	if !strings.Contains(allowedMethods, http.MethodDelete) {
		t.Fatalf("Access-Control-Allow-Methods = %q, want to contain DELETE", allowedMethods)
	}

	if got := response.Header().Get("Access-Control-Allow-Origin"); got != "http://192.168.1.59:7000" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want configured origin", got)
	}
}
