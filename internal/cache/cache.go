package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"myservice/internal/models"
	"time"

	"github.com/redis/go-redis/v9"
)

type Cache interface {
	GetUser(ctx context.Context, id int64) (*models.User, error)
	SetUser(ctx context.Context, u *models.User, ttl time.Duration) error
	DeleteUser(ctx context.Context, id int64) error
}

type redisCache struct {
	client *redis.Client
	prefix string
}

func NewRedisCache(client *redis.Client) Cache {
	return &redisCache{client: client, prefix: "user: "}
}

func (r *redisCache) key(id int64) string {
	return fmt.Sprintf("%s%d", r.prefix, id)
}

func (r *redisCache) GetUser(ctx context.Context, id int64) (*models.User, error) {
	val, err := r.client.Get(ctx, r.key(id)).Result()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var u models.User
	if err := json.Unmarshal([]byte(val), &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *redisCache) SetUser(ctx context.Context, u *models.User, ttl time.Duration) error {
	b, err := json.Marshal(u)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, r.key(u.ID), b, ttl).Err()
}

func (r *redisCache) DeleteUser(ctx context.Context, id int64) error {
	return r.client.Del(ctx, r.key(id)).Err()
}
