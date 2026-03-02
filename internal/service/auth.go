package service

import (
	"context"
	"errors"
	"time"

	"github.com/SaoGmn/deviceops/internal/domain"
	jwtinfra "github.com/SaoGmn/deviceops/internal/infra/jwt"
	"github.com/SaoGmn/deviceops/internal/infra/logger"
	"github.com/SaoGmn/deviceops/internal/infra/token"
	"github.com/SaoGmn/deviceops/internal/repository"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

var (
	ErrEmailAlreadyExists    = errors.New("email already exists")
	ErrInvalidUserOrPassword = errors.New("invalid email or password")
	ErrUserNotFound          = errors.New("user not found")
	ErrInvalidRefreshToken   = errors.New("invalid refresh token")
)

type AuthService struct {
	repo              domain.UserRepository
	jwt               *jwtinfra.JWTManager
	refreshTokenStore domain.RefreshTokenStore
}

func NewAuthService(repo domain.UserRepository, jwt *jwtinfra.JWTManager, store domain.RefreshTokenStore) *AuthService {
	return &AuthService{
		repo:              repo,
		jwt:               jwt,
		refreshTokenStore: store,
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
		CTime:    time.Now(),
		UTime:    time.Now(),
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

	//生成access token
	accessTokenStr, err := svc.jwt.NewAccessToken(u.Id)
	if err != nil {
		log.Error("access token generate failed", zap.Error(err))
		return LoginResult{}, err
	}

	//生成refresh token
	refreshToken, err := token.NewRefreshToken(7 * 24 * time.Hour)
	if err != nil {
		log.Error("refresh token generate failed", zap.Error(err))
		return LoginResult{}, err
	}

	err = svc.refreshTokenStore.Save(ctx, refreshToken.Hash, u.Id, 24*time.Hour)
	if err != nil {
		log.Error("refresh token save failed", zap.Error(err))
	}
	result := LoginResult{
		UserID:          u.Id,
		AccessTokenStr:  accessTokenStr,
		RefreshTokenStr: refreshToken.Plain,
	}
	log.Debug("login success")
	return result, nil
}

func (svc *AuthService) Refresh(ctx context.Context, tokenHash string) (string, error) {
	log := logger.GetLoggerFromContext(ctx)
	log.Debug("refresh started")
	uid, err := svc.refreshTokenStore.GetUserIDByToken(ctx, tokenHash)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			log.Warn("invalid refresh token", zap.Error(err))
			return "", ErrInvalidRefreshToken
		}
		return "", err
	}
	accessToken, err := svc.jwt.NewAccessToken(uid)
	if err != nil {
		return "", err
	}
	log.Debug("refresh completed")
	return accessToken, nil
}
