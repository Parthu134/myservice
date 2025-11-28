package service

import (
	"context"
	"errors"
	"myservice/internal/models"
	"myservice/internal/repo"
	"myservice/internal/cache"
	"time"

)

type UserService interface {
	GetUser(ctx context.Context, id int64) (*models.User, error)
	CreateUser(ctx context.Context, name, email string) (*models.User, error)
}

type userService struct {
	repo  repo.UserRepo
	cache cache.Cache
}

func NewUserService(r repo.UserRepo, c cache.Cache) UserService {
	return &userService{repo: r, cache: c}
}

func (s *userService) GetUser(ctx context.Context, id int64) (*models.User, error) {
	if s.cache != nil {
		if u, err := s.cache.GetUser(ctx, id); err == nil && u != nil {
			return u, nil
		}
	}
	u, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if u == nil {
		return nil, nil
	}
	if s.cache != nil {
		_ = s.cache.SetUser(ctx, u, 10*time.Minute)
	}
	return u, nil
}

func (s *userService) CreateUser(ctx context.Context, name, email string) (*models.User, error) {
	if name == "" || email == "" {
		return nil, errors.New("name/email required")
	}
	u := models.User{Name: name, Email: email}
	if err := s.repo.Create(ctx, &u); err != nil {
		return nil, err
	}
	if s.cache != nil {
		_ = s.cache.SetUser(ctx, &u, 10*time.Minute)
	}
	return &u, nil
}
