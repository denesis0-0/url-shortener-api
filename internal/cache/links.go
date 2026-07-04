package cache

import (
	"context"
	"errors"
	"time"

	"github.com/redis/go-redis/v9"
)

var ErrCacheMiss = errors.New("cache miss")

func linkKey(code string) string {
	return "link:" + code
}

func (r *Redis) GetOriginalURL(ctx context.Context, code string) (string, error) {
	originalURL, err := r.Client.Get(ctx, linkKey(code)).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return "", ErrCacheMiss
		}

		return "", err
	}

	return originalURL, nil
}

func (r *Redis) SetOriginalURL(ctx context.Context, code string, originalURL string, ttl time.Duration) error {
	return r.Client.Set(ctx, linkKey(code), originalURL, ttl).Err()
}

func (r *Redis) DeleteOriginalURL(ctx context.Context, code string) error {
	return r.Client.Del(ctx, linkKey(code)).Err()
}
