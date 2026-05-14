package cache

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

var ctx = context.Background()

type RedisClient struct {
	Client *redis.Client
}

func NewRedis() *RedisClient {
	rdb := redis.NewClient(&redis.Options{
		Addr: "redis:6379",
	})

	return &RedisClient{Client: rdb}
}

func (r *RedisClient) Set(key string, value string) {
	r.Client.Set(ctx, key, value, 5*time.Minute)
}

func (r *RedisClient) Get(key string) (string, error) {
	return r.Client.Get(ctx, key).Result()
}

func (r *RedisClient) Delete(key string) {
	r.Client.Del(ctx, key)
}