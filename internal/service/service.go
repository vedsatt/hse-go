package service

import (
	"context"
	"errors"
	"hse-project/internal/models"
	"hse-project/pkg/token"
)

type Repository interface {
	DatabaseTest(ctx context.Context, cmd string) (string, error)
	CreateUser(ctx context.Context, user models.User) (string, error)
	GetByLogin(ctx context.Context, login string) (models.User, error)
}

type Service struct {
	repo  Repository
	token token.Manager
}

func NewService(repo Repository) *Service {
	return &Service{
		repo: repo,
	}
}

func (s *Service) Hello() []byte {
	return []byte("Hello!")
}

func (s *Service) DatabaseTest(ctx context.Context, cmd string) (string, error) {
	resp, err := s.repo.DatabaseTest(ctx, cmd)
	if err != nil {
		return "", err
	}

	return resp, nil
}

func (s *Service) Register(ctx context.Context, login, password string) (string, error) {
	hash := hashPassword(password)

	user := models.User{
		Login:    login,
		PassHash: hash,
	}

	return s.repo.CreateUser(ctx, user)
}

func (s *Service) Login(ctx context.Context, login, password string) (string, error) {
	user, err := s.repo.GetByLogin(ctx, login)
	if err != nil {
		return "", err
	}

	if !checkPassword(password, user.PassHash) {
		return "", errors.New("invalid credentials")
	}

	return s.token.New(user.ID)
}
