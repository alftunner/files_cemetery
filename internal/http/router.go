package httpapi

import (
	"files-cemetery/internal/http/handlers"
	"net/http"
)

func NewRouter(h handlers.Handlers) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", handlers.Health)
	mux.HandleFunc("GET /api/files", handlers.FileList)
	mux.HandleFunc("POST /api/files", h.UploadFile)
	return mux
}
