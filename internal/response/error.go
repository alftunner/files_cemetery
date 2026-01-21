package response

import "net/http"

type ErrorBody struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func WriteError(writer http.ResponseWriter, status int, code, message string) {
	var body ErrorBody
	body.Error.Code = code
	body.Error.Message = message
	WriteJSON(writer, status, body)
}

func BadRequest(writer http.ResponseWriter, message string) {
	WriteError(writer, http.StatusBadRequest, "bad_request", message)
}

func InternalServerError(writer http.ResponseWriter, message string) {
	WriteError(writer, http.StatusInternalServerError, "internal_server_error", message)
}

func EntityTooLarge(writer http.ResponseWriter, message string) {
	WriteError(writer, http.StatusRequestEntityTooLarge, "request_body_too_large", message)
}
