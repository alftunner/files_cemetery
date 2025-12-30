package handlers

import (
	"encoding/json"
	"files-cemetery/internal/response"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFileListDefault(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/files", nil)
	recorder := httptest.NewRecorder()

	FileList(recorder, request)
	if recorder.Code != http.StatusOK {
		t.Fatalf("expected status=ok")
	}
	var body fileListResponse
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json %v", err)
	}
	if body.Page != 1 || body.PageSize != 50 {
		t.Fatalf("invalid default params")
	}
}

func TestFileListBadRequest(t *testing.T) {
	request := httptest.NewRequest("GET", "/api/files?page=0", nil)
	recorder := httptest.NewRecorder()

	FileList(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, recorder.Code)
	}
	var body response.ErrorBody
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("invalid json %v", err)
	}

	if body.Error.Code != "bad_request" {
		t.Fatalf("expected code=%q, got %q", "bad_request", body.Error.Code)
	}
}
