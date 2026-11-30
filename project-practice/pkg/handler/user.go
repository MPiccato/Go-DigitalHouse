package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"project-practice/internal/user"
	"project-practice/pkg/transport"
	"strconv"
)

func NewUserHTTPService(ctx context.Context, router *http.ServeMux, endpoints user.Endpoints) {
	router.HandleFunc("/users/", UserServer(ctx, endpoints))
}

func UserServer(ctx context.Context, endpoint user.Endpoints) func(w http.ResponseWriter, r *http.Request) {
	return func(w http.ResponseWriter, r *http.Request) {

		//Busco el indice de la búsqueda
		//Defino la url
		url := r.URL.Path

		log.Println(url) // Muestro URL en terminal

		path, cantPedazos := transport.CleanURL(url)
		//fmt.Println("Largo: ", len(path))
		//Encuentro el valor del ID a buscar
		id := path[len(path)-2]

		params := make(map[string]string)
		params["userID"] = id

		trans := transport.New(w, r, context.WithValue(ctx, "params", params))

		var end user.Controller
		var deco func(context.Context, *http.Request) (interface{}, error)

		switch r.Method {
		case http.MethodGet:
			switch cantPedazos {
			case 3:
				// trans.Server(
				end = endpoint.GetAll
				deco = decodeGetAllUsers
				// 	encodeResponse,
				// 	encodeError)

			case 4:
				// trans.Server(
				// 	nil,
				end = endpoint.Get
				deco = decodeGetUsers
				// 	encodeResponse,
				// 	encodeError)

			}

		case http.MethodPost:
			switch cantPedazos {
			case 3:
				// trans.Server(
				end = endpoint.Create
				deco = decodeCreateUser
				// 	encodeResponse,
				// 	encodeError)

			}
		case http.MethodPatch:
			switch cantPedazos {
			case 4:
				// trans.Server(
				end = endpoint.Update
				deco = decodeUpdateUser
				// 	encodeResponse,
				// 	encodeError)

			}
		}
		if end != nil && deco != nil {
			trans.Server(
				transport.Endpoint(end),
				deco,
				encodeResponse,
				encodeError)
		} else {
			InvalidMethod(w)
		}

	}
}

func decodeGetUsers(ctx context.Context, r *http.Request) (interface{}, error) {
	params := ctx.Value("params").(map[string]string)

	id, err := strconv.ParseUint(params["userID"], 10, 64)
	if err != nil {
		return nil, err
	}
	fmt.Println("id: ", id)
	return user.GetReq{ID: id}, nil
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

func decodeUpdateUser(ctx context.Context, r *http.Request) (interface{}, error) {

	var req user.UpdateReq

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		return nil, fmt.Errorf("error al decodificar body: %w", err)
	}
	params := ctx.Value("params").(map[string]string)

	id, err := strconv.ParseUint(params["userID"], 10, 64)
	if err != nil {
		return nil, err
	}

	req.ID = id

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
