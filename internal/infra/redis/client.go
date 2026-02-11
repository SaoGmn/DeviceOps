package redissotre

import (
	"context"
	"time"

	"github.com/SaoGmn/deviceops/config/config"
	redis "github.com/redis/go-redis/v9"
)

func NewClient() *redis.Client {
	rdb := redis.NewClient(&redis.Options{
		Addr:         config.Config.Redis.Addr,
		DialTimeout:  3 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		panic(err)
	}
	return rdb
}
