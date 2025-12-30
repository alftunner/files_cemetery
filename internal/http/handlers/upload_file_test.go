package handlers

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUploadFileSuccess(t *testing.T) {
	var buf bytes.Buffer
	multipartWriter := multipart.NewWriter(&buf)

	fileWriter, err := multipartWriter.CreateFormFile("file", "test.txt")
	if err != nil {
		t.Fatal(err)
	}

	_, err = fileWriter.Write([]byte("Hello World"))
	if err != nil {
		t.Fatal(err)
	}

	err = multipartWriter.Close()
	if err != nil {
		t.Fatal(err)
	}

	request := httptest.NewRequest("POST", "/api/files", &buf)
	request.Header.Set("Content-Type", multipartWriter.FormDataContentType())
	recorder := httptest.NewRecorder()

	h := Handlers{
		StorageDir:    t.TempDir(),
		MaxUploadSize: 50 * 1024 * 1024,
	}

	h.UploadFile(recorder, request)

	if recorder.Code != http.StatusCreated {
		t.Errorf("expecting %d, got %d", http.StatusCreated, recorder.Code)
	}
	if recorder.Body.Len() == 0 {
		t.Fatalf("empty body, status=%d", recorder.Code)
	}
	var body File
	err = json.Unmarshal(recorder.Body.Bytes(), &body)
	if err != nil {
		t.Fatal(err)
	}
	if body.Name != "test.txt" || body.Id == "" {
		t.Errorf("invalid json")
	}
}
