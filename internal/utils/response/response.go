package response

import (
	"encoding/json"
	"errors"
	"net/http"

	"si-pesona-backend/internal/apperror"
)

// BaseResponse adalah format baku balasan API kita
type BaseResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// JSON mengirimkan balasan sukses atau standar
func JSON(w http.ResponseWriter, statusCode int, message string, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	json.NewEncoder(w).Encode(BaseResponse{
		Status:  statusCode,
		Message: message,
		Data:    data,
	})
}

// Error menangani error dari Service dan memetakannya ke HTTP Status Code
func Error(w http.ResponseWriter, err error) {
	statusCode := http.StatusInternalServerError
	message := apperror.ErrInternalServer.Error()

	switch {
	case errors.Is(err, apperror.ErrNotFound):
		statusCode = http.StatusNotFound
		message = err.Error()
	case errors.Is(err, apperror.ErrDuplicateData):
		statusCode = http.StatusConflict
		message = err.Error()
	case errors.Is(err, apperror.ErrInvalidInput):
		statusCode = http.StatusBadRequest
		message = err.Error()
	case errors.Is(err, apperror.ErrUnauthorized):
		statusCode = http.StatusUnauthorized
		message = err.Error()
	case errors.Is(err, apperror.ErrForbidden):
		statusCode = http.StatusForbidden
		message = err.Error()
	}

	JSON(w, statusCode, message, nil)
}
