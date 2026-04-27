package service

import (
	"context"
	"errors"
	"fmt"
	"hse-project/internal/models"
)

type Repository interface {
	DatabaseTest(ctx context.Context, cmd string) (string, error)
	CreateUser(ctx context.Context, user models.User) (string, error)
	GetByLogin(ctx context.Context, login string) (models.User, error)
	CreateOrder(ctx context.Context, userID string, status string) (string, error)
	GetOrdersByUser(ctx context.Context, userID string) ([]models.Order, error)
}

type TokenManager interface {
	New(userID string) (string, error)
	Parse(tokenStr string) (string, error)
}

type Service struct {
	repo Repository
	tm   TokenManager
}

func NewService(repo Repository, tm TokenManager) *Service {
	return &Service{
		repo: repo,
		tm:   tm,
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

	return s.tm.New(user.ID)
}

func (s *Service) CreateOrder(ctx context.Context) (string, error) {
	userID := ctx.Value("user_id").(string)

	if userID == "" {
		return "", fmt.Errorf("empty user id")
	}

	return s.repo.CreateOrder(ctx, userID, "created")
}

func (s *Service) GetOrders(ctx context.Context) ([]models.Order, error) {
	userID := ctx.Value("user_id").(string)

	if userID == "" {
		return nil, fmt.Errorf("empty user id")
	}

	return s.repo.GetOrdersByUser(ctx, userID)
}
