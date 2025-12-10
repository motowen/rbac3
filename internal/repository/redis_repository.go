package repository

import (
	"context"
	"rbac5/internal/domain"
	"time"

	"github.com/redis/go-redis/v9"
)

type redisCacheRepository struct {
	client *redis.Client
}

func NewRedisCacheRepository(addr string) domain.CacheRepository {
	return &redisCacheRepository{
		client: redis.NewClient(&redis.Options{
			Addr: addr,
		}),
	}
}

func (r *redisCacheRepository) Get(ctx context.Context, key string) (string, error) {
	return r.client.Get(ctx, key).Result()
}

func (r *redisCacheRepository) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return r.client.Set(ctx, key, value, ttl).Err()
}
