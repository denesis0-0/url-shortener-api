package cache

import (
	"context"
	"time"
)

func rateLimitKey(key string) string {
	return "rate_limit:" + key
}

func (r *Redis) Allow(ctx context.Context, key string, limit int64, window time.Duration) (bool, int64, error) {
	redisKey := rateLimitKey(key)

	count, err := r.Client.Incr(ctx, redisKey).Result()
	if err != nil {
		return false, 0, err
	}

	if count == 1 {
		if err := r.Client.Expire(ctx, redisKey, window).Err(); err != nil {
			return false, 0, err
		}
	}

	if count > limit {
		return false, count, nil
	}

	return true, count, nil
}
