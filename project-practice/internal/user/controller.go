package user

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

type (
	Controller func(ctx context.Context, request interface{}) (response interface{}, err error)
	Endpoints  struct {
		Create Controller
		GetAll Controller
		Get    Controller
		Update Controller
	}

	GetReq struct {
		ID uint64 `json:"id"`
	}

	CreateReq struct {
		FirstName string `json:"first_name"`
		LastName  string `json:"last_name"`
		Email     string `json:"email"`
	}
	UpdateReq struct {
		ID        uint64  `json:"-"`
		FirstName *string `json:"first_name"`
		Name      *string `json:"name,omitempty"`
		LastName  *string `json:"last_name"`
		Email     *string `json:"email"`
	}
)

func MakeEndpoints(ctx context.Context, s Service) Endpoints {
	return Endpoints{
		Create: makeCreateEndpoints(s),
		GetAll: makeGetAllEndpoints(s),
		Get:    makeGetByIDEndpoints(s),
		Update: makeUpdateEndpoints(s),
	}

}

func makeCreateEndpoints(s Service) Controller {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(CreateReq)
		user, err := s.Create(ctx, req.FirstName, req.LastName, req.Email)
		if err != nil {
			return nil, err
		}
		if req.FirstName == "" {
			return nil, ErrFirstNameRequired
		}
		if req.LastName == "" {
			return nil, ErrLastNameRequired
		}
		return user, nil
	}
}

func makeGetAllEndpoints(s Service) Controller {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		users, err := s.GetAll(ctx)
		if err != nil {
			return nil, err
		}
		return users, nil
	}
}

func makeGetByIDEndpoints(s Service) Controller {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(GetReq)
		user, err := s.Get(ctx, req.ID)
		if err != nil {
			return nil, err
		}

		return user, nil
	}
}

func makeUpdateEndpoints(s Service) Controller {
	return func(ctx context.Context, request interface{}) (response interface{}, err error) {
		req := request.(UpdateReq)
		if req.FirstName == nil && req.Name != nil {
			req.FirstName = req.Name
		}

		if req.FirstName != nil && *req.FirstName == "" {
			return nil, ErrFirstNameRequired
		}
		if req.LastName != nil && *req.LastName == "" {
			return nil, ErrLastNameRequired
		}

		if err := s.Update(ctx, req.ID, req.FirstName, req.LastName, req.Email); err != nil {
			return nil, err
		}
		user, err := s.Get(ctx, req.ID)
		if err != nil {
			return nil, err
		}
		return user, nil
	}
}

func DataResponse(w http.ResponseWriter, statusCode int, data interface{}) {
	value, err := json.Marshal(data)
	if err != nil {
		MsgResponse(w, http.StatusBadRequest, err.Error())
		return
	}
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"Status": %d, "data": %s}`, statusCode, value)

}

func MsgResponse(w http.ResponseWriter, statusCode int, message string) {
	w.WriteHeader(statusCode)
	fmt.Fprintf(w, `{"message": "%s"}`, message)
}
