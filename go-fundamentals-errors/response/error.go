package response

import (
	"encoding/json"
	"net/http"
)

type ErrorResponse struct {
	Status  int    `json:"status"`
	Message string `json:"message"`
}

func InternalServerError(msg string) Response {
	if msg == "" {
		msg = "Internal Server Error"
	}
	return newError(msg, http.StatusInternalServerError)
}
func NotFound(msg string) Response {
	if msg == "" {
		msg = "Not Found"
	}
	return newError(msg, http.StatusNotFound)
}
func BadRequest(msg string) Response {
	if msg == "" {
		msg = "Bad Request"
	}
	return newError(msg, http.StatusBadRequest)
}
func Unauthorized(msg string) Response {
	if msg == "" {
		msg = "Unauthorized"
	}
	return newError(msg, http.StatusUnauthorized)
}
func Forbidden(msg string) Response {
	if msg == "" {
		msg = "Forbidden"
	}
	return newError(msg, http.StatusForbidden)
}

//Constructor

func newError(msg string, code int) Response {
	return &ErrorResponse{
		Message: msg,
		Status:  code,
	}
}

func (e ErrorResponse) StatusCode() int {
	return e.Status
}

func (e ErrorResponse) GetBody() ([]byte, error) {
	return json.Marshal(e)
}

func (e ErrorResponse) Error() string {
	return e.Message
}

func (e ErrorResponse) GetData() interface{} {
	return nil
}
