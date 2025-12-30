package handlers

import (
	"files-cemetery/internal/response"
	"net/http"
)

type healthResponse struct {
	Status string `json:"status"`
}

func Health(writer http.ResponseWriter, request *http.Request) {
	response.WriteJSON(writer, http.StatusOK, healthResponse{Status: "ok"})
}
