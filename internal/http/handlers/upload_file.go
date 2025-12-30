package handlers

import (
	"files-cemetery/internal/response"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func (h Handlers) UploadFile(writer http.ResponseWriter, request *http.Request) {
	request.Body = http.MaxBytesReader(writer, request.Body, h.MaxUploadSize)
	err := request.ParseMultipartForm(32 << 20)
	if err != nil {
		response.BadRequest(writer, err.Error())
		return
	}
	if request.MultipartForm != nil {
		defer func(MultipartForm *multipart.Form) {
			err := MultipartForm.RemoveAll()
			if err != nil {
				response.BadRequest(writer, err.Error())
				return
			}
		}(request.MultipartForm)
	}
	file, header, err := request.FormFile("file")
	defer func(file multipart.File) {
		err := file.Close()
		if err != nil {
			response.BadRequest(writer, err.Error())
			return
		}
	}(file)
	if err != nil {
		response.BadRequest(writer, err.Error())
		return
	}
	dir := h.StorageDir
	if err := os.MkdirAll(dir, 0755); err != nil {
		response.InternalServerError(writer, err.Error())
		return
	}
	id := strconv.FormatInt(time.Now().UnixNano(), 10)
	newFile, err := os.Create(filepath.Join(dir, id))
	defer func(newFile *os.File) {
		err := newFile.Close()
		if err != nil {
			response.BadRequest(writer, err.Error())
			return
		}
	}(newFile)
	if err != nil {
		response.InternalServerError(writer, err.Error())
		return
	}
	size, err := io.Copy(newFile, file)
	if err != nil {
		response.InternalServerError(writer, err.Error())
		return
	}
	mime := strings.TrimSpace(header.Header.Get("Content-Type"))
	if mime == "" {
		mime = "application/octet-stream"
	}
	originalName := header.Filename

	response.WriteJSON(writer, http.StatusCreated, File{
		Id:        id,
		Name:      originalName,
		Size:      size,
		Mime:      mime,
		CreatedAt: time.Now().UTC(),
	})
}
