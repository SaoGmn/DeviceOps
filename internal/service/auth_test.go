package service

import (
	"context"
	"errors"
	"testing"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
)

type mockUserRepo struct {
	getByID    func(ctx context.Context, id int64) (*domain.User, error)
	getByEmail func(ctx context.Context, email string) (*domain.User, error)
	create     func(ctx context.Context, u *domain.User) error
}

func (m *mockUserRepo) GetByID(ctx context.Context, id int64) (*domain.User, error) {
	if m.getByID != nil {
		return m.getByID(ctx, id)
	}
	return nil, errors.New("not implemented")
}

func (m *mockUserRepo) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return m.getByEmail(ctx, email)
}

func (m *mockUserRepo) Create(ctx context.Context, u *domain.User) error {
	return m.create(ctx, u)
}

func TestAuthService_Register_Success(t *testing.T) {
	logger.Init(true)
	repo := &mockUserRepo{
		getByEmail: func(ctx context.Context, email string) (*domain.User, error) {
			return nil, repository.ErrUserNotFound
		},
		create: func(ctx context.Context, u *domain.User) error {
			if u.Email == "" || u.Password == "" {
				t.Fatalf("expected email/password to be set")
			}
			return nil
		},
	}

	svc := NewAuthService(repo, nil, nil)
	err := svc.Register(context.Background(), RegisterCommand{
		Email:    "a@b.com",
		Password: "P@ssw0rd!",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestAuthService_Register_EmailAlreadyExists(t *testing.T) {
	logger.Init(true)
	repo := &mockUserRepo{
		getByEmail: func(ctx context.Context, email string) (*domain.User, error) {
			return &domain.User{Id: 1, Email: email}, nil
		},
		create: func(ctx context.Context, u *domain.User) error {
			t.Fatalf("create should not be called when user exists")
			return nil
		},
	}

	svc := NewAuthService(repo, nil, nil)
	err := svc.Register(context.Background(), RegisterCommand{
		Email:    "a@b.com",
		Password: "P@ssw0rd!",
	})
	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf("expected ErrEmailAlreadyExists, got %v", err)
	}
}
