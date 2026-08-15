package httpx

import (
	"encoding/json"
	"goVkMessanger/internal/dto"
	appErr "goVkMessanger/internal/errors"
	"net/http"
)

func JSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func Error(w http.ResponseWriter, err error) {
	if ae, ok := err.(appErr.AppError); ok {
		JSON(w, ae.HTTPStatus, dto.ErrorResponse{
			Error: dto.ErrorBody{
				Code:    ae.Code,
				Message: ae.Message,
			},
		})
		return
	}
}
