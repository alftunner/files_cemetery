package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHealth(t *testing.T) {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	recorder := httptest.NewRecorder()

	Health(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Errorf("expecting %d, got %d", http.StatusOK, recorder.Code)

		var body map[string]any
		if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
			t.Fatalf("invalid json %v", err)
		}

		if body["status"] != "OK" {
			t.Fatalf("expected status=ok, got %v", body["status"])
		}
	}
}
