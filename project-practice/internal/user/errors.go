package user

import (
	"errors"
	"fmt"
)

var (
	ErrFirstNameRequired = errors.New("first name is required")
	ErrLastNameRequired  = errors.New("last name is required")
)

type ErrNotFound struct {
	Id uint64
}

func (e *ErrNotFound) Error() string {
	return fmt.Sprintf("user %d not found", e.Id)
}
