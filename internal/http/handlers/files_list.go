package handlers

import (
	"files-cemetery/internal/response"
	"net/http"
	"time"
)

type File struct {
	Id        string    `json:"id"`
	Name      string    `json:"name"`
	Size      int64     `json:"size"`
	Mime      string    `json:"mime"`
	CreatedAt time.Time `json:"createdAt"`
}
type fileListResponse struct {
	Items    []File `json:"items"`
	Page     int    `json:"page"`
	PageSize int    `json:"pageSize"`
	Total    int    `json:"total"`
}

func FileList(writer http.ResponseWriter, request *http.Request) {
	query := request.URL.Query()
	page := 1
	if tempPage := query.Get("page"); tempPage != "" {
		pageInt, err := parseIntQuery(tempPage)
		if err != nil {
			return
		}
		page = pageInt
	}

	pageSize := 50
	if tempPageSize := query.Get("pageSize"); tempPageSize != "" {
		pageSizeInt, err := parseIntQuery(tempPageSize)
		if err != nil {
			return
		}
		pageSize = pageSizeInt
	}
	if page < 1 || pageSize > 200 || pageSize < 1 {
		response.BadRequest(writer, "Invalid params")
		return
	}

	response.WriteJSON(writer, http.StatusOK, fileListResponse{
		Page:     page,
		PageSize: pageSize,
		Total:    1,
		Items: []File{
			{
				Id:        "1",
				Name:      "test",
				Mime:      "image/jpeg",
				Size:      0,
				CreatedAt: time.Now().UTC(),
			},
		},
	})
}
