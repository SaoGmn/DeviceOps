package repository

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

var (
	ErrRefreshTokenNotFound = errors.New("refresh token not found")
)

type RedisRefreshTokenStore struct {
	rdb redis.Cmdable
}

func NewRedisRefreshTokenStore(client redis.Cmdable) *RedisRefreshTokenStore {
	return &RedisRefreshTokenStore{rdb: client}
}

func (s *RedisRefreshTokenStore) Save(ctx context.Context, tokenHash string, userID int64, ttl time.Duration) error {
	key := "refresh:" + tokenHash
	return s.rdb.Set(ctx, key, userID, ttl).Err()
}

func (s *RedisRefreshTokenStore) GetUserIDByToken(ctx context.Context, tokenHash string) (int64, error) {
	key := "refresh:" + tokenHash
	uidStr, err := s.rdb.Get(ctx, key).Result()
	if err != nil {
		//未查找到key
		if errors.Is(err, redis.Nil) {
			return -1, ErrUserNotFound
		}
		//系统错误
		return -1, err
	}
	uid, err := strconv.ParseInt(uidStr, 10, 64)
	if err != nil {
		return -1, err
	}
	return uid, nil
}

func (s *RedisRefreshTokenStore) Revoke(ctx context.Context, tokenHash string) error {
	key := "refresh:" + tokenHash
	return s.rdb.Del(ctx, key).Err()
}
