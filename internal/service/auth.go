package service

import (
	"context"
	"errors"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"go.uber.org/zap"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrInvalidUserOrPassword = errors.New("invalid email or password")
	ErrUserNotFound          = errors.New("user not found")
)

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
	ExistsByEmail(ctx context.Context, email string) (bool, error)
}

type AuthService struct {
	repo UserRepository
}

func NewAuthService(repo UserRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

type RegisterCommand struct {
	Email    string
	Password string
}

func (svc *AuthService) Register(ctx context.Context, cmd RegisterCommand) error {
	log := logger.GetLoggerFromContext(ctx)
	log.Info("registration started")
	//先查email是否存在
	_, err := svc.repo.GetByEmail(ctx, cmd.Email)
	//Email已存在
	if err == nil {
		log.Warn("registration failed", zap.Error(err), zap.String("email", cmd.Email))
		return ErrEmailAlreadyExists
	}
	//db错误
	if err != nil && !errors.Is(err, repository.ErrUserNotFound) {
		log.Error("get user by email failed", zap.Error(err), zap.String("email", cmd.Email))
		return err
	}
	//Email不存在
	//加密
	hash, err := bcrypt.GenerateFromPassword([]byte(cmd.Password), bcrypt.DefaultCost)
	if err != nil {
		log.Error("密码加密失败")
		return err
	}
	cmd.Password = string(hash)

	err = svc.repo.Create(ctx, &domain.User{
		Email:    cmd.Email,
		Password: cmd.Password,
	})
	if err != nil {
		if errors.Is(err, repository.ErrUserDuplicateEmail) {
			log.Warn("registration failed", zap.Error(err), zap.String("email", cmd.Email))
			return ErrEmailAlreadyExists
		}
		return err
	}
	return nil
}
