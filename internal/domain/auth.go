package domain

import (
	"context"
	"time"
)

type RefreshTokenStore interface {
	Save(ctx context.Context, tokenHash string, userID int64, ttl time.Duration) error
	GetUserIDByToken(ctx context.Context, tokenHash string) (int64, error)
	Revoke(ctx context.Context, tokenHash string) error
}
