package service

import (
	"context"
	"errors"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	"github.com/SaoGmn/deviceops/internal/logger"
	"github.com/SaoGmn/deviceops/internal/repository"
	"github.com/golang-jwt/jwt/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrInvalidUserOrPassword = errors.New("invalid email or password")
	ErrUserNotFound          = errors.New("user not found")
)

type UserRepository interface {
	Create(ctx context.Context, u *domain.User) error
	GetByID(ctx context.Context, id int64) (*domain.User, error)
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type AuthService struct {
	repo UserRepository
}

func NewAuthService(repo UserRepository) *AuthService {
	return &AuthService{
		repo: repo,
	}
}

func (svc *AuthService) Register(ctx context.Context, cmd RegisterCommand) error {
	log := logger.GetLoggerFromContext(ctx)
	log.Debug("registration started")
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
		log.Error("password encrypt failed")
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
	log.Debug("registration success")
	return nil
}

func (svc *AuthService) Login(ctx context.Context, email string, password string) (LoginResult, error) {
	log := logger.GetLoggerFromContext(ctx)
	u, err := svc.repo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			log.Debug("user not found",
				zap.String("email", email))
			return LoginResult{}, ErrInvalidUserOrPassword
		}
		log.Error("get user by email failed",
			zap.Error(err))
		return LoginResult{}, err
	}
	//检验密码
	err = bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password))
	if err != nil {
		log.Debug("password validation failed")
		return LoginResult{}, ErrInvalidUserOrPassword
	}

	//生成token
	tokenClaims := TokenClaims{
		Uid: u.Id,
		RegisteredClaims: jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(24 * time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS512, tokenClaims)
	tokenStr, err := token.SignedString([]byte("my-secret-key"))
	if err != nil {
		log.Error("token generate failed", zap.Error(err))
		return LoginResult{}, err
	}

	result := LoginResult{
		UserID:   u.Id,
		TokenStr: tokenStr,
	}
	log.Debug("login success")
	return result, nil
}

type TokenClaims struct {
	jwt.RegisteredClaims
	Uid int64
}
