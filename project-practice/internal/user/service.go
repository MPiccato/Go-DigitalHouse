package user

import (
	"context"
	"log"
	"project-practice/internal/domain"
)

type (
	Service interface {
		Create(ctx context.Context, firstName, lastName, email string) (*domain.User, error)
		GetAll(ctx context.Context) ([]domain.User, error)
		Get(ctx context.Context, id uint64) (*domain.User, error)
		Update(ctx context.Context, id uint64, firstName, lastName, email *string) error
	}
	service struct {
		repo Repository
		log  *log.Logger
	}
)

func NewService(r Repository, l *log.Logger) Service {
	return &service{
		repo: r,
		log:  l,
	}
}

func (s service) Create(ctx context.Context, firstName, lastName, email string) (*domain.User, error) {
	user := &domain.User{
		FirstName: firstName,
		LastName:  lastName,
		Email:     email,
	}
	if err := s.repo.Create(ctx, user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s service) GetAll(ctx context.Context) ([]domain.User, error) {
	users, err := s.repo.GetAll(ctx)

	if err != nil {
		return nil, err
	}

	return users, nil
}

func (s service) Get(ctx context.Context, id uint64) (*domain.User, error) {
	user, err := s.repo.Get(ctx, id)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s service) Update(ctx context.Context, id uint64, firstName, lastName, email *string) error {
	if err := s.repo.Update(ctx, id, firstName, lastName, email); err != nil {
		return err
	}

	return nil
}
