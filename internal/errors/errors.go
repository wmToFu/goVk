package errors

import "net/http"

type AppError struct {
	Code       string
	Message    string
	HTTPStatus int
}

func (e AppError) Error() string { return e.Message }

func BadRequest(code, msg string) AppError {
	return AppError{Code: code, Message: msg, HTTPStatus: http.StatusBadRequest}
}
func NotFound(code, msg string) AppError {
	return AppError{Code: code, Message: msg, HTTPStatus: http.StatusNotFound}
}
func Conflict(code, msg string) AppError {
	return AppError{Code: code, Message: msg, HTTPStatus: http.StatusConflict}
}
func Internal(code, msg string) AppError {
	return AppError{Code: code, Message: msg, HTTPStatus: http.StatusInternalServerError}
}
func Forbidden(code, msg string) AppError {
	return AppError{Code: code, Message: msg, HTTPStatus: http.StatusForbidden}
}
