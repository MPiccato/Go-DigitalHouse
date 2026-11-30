package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"project-practice/internal/user"
	"project-practice/pkg/transport"
)

func NewUserHTTPService(ctx context.Context, router *http.ServeMux, endpoints user.Endpoints) {
	router.HandleFunc("/users", UserServer(ctx, endpoints))
}

func UserServer(ctx context.Context, endpoint user.Endpoints) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		trans := transport.New(w, r, ctx)
		switch r.Method {
		case http.MethodGet:
			trans.Server(
				transport.Endpoint(endpoint.GetAll),
				decodeGetAllUsers,
				encodeResponse,
				encodeError)
			return
		case http.MethodPost:
			trans.Server(
				transport.Endpoint(endpoint.Create),
				decodeCreateUser,
				encodeResponse,
				encodeError)
			return
		}
		InvalidMethod(w)

	}
}

func decodeGetAllUsers(ctx context.Context, r *http.Request) (interface{}, error) {
	return nil, nil
}

func decodeCreateUser(ctx context.Context, r *http.Request) (interface{}, error) {

	var req user.CreateReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("bad request")
	}
	return req, nil
}

func encodeResponse(ctx context.Context, w http.ResponseWriter, response interface{}) error {
	data, err := json.Marshal(response)
	if err != nil {

		return err
	}
	statusCode := http.StatusOK

	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"Status": %d, "data": %s}`, statusCode, data)
	return nil
}

func encodeError(_ context.Context, err error, w http.ResponseWriter) {
	statusCode := http.StatusInternalServerError
	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"Status": %d, "message": "%s"}`, statusCode, err.Error())

}

func InvalidMethod(w http.ResponseWriter) {
	statusCode := http.StatusMethodNotAllowed
	w.WriteHeader(statusCode)
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	fmt.Fprintf(w, `{"Status": %d, "message": "Invalid Method"}`, statusCode)
}
