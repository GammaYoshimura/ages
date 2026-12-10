package httpapi_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"edades/server/internal/httpapi"
)

func TestSalud(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/salud", nil)
	response := httptest.NewRecorder()
	httpapi.Handler().ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("GET /salud status = %d, se esperaba 200", response.Code)
	}
	if got := response.Body.String(); got != "{\"estado\":\"ok\"}\n" {
		t.Fatalf("GET /salud body = %q", got)
	}
}
