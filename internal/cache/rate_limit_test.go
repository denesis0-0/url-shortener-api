package cache

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestRateLimitAllow(t *testing.T) {
	redisAddr := os.Getenv("REDIS_ADDR")
	if redisAddr == "" {
		redisAddr = "localhost:6380"
	}

	ctx := context.Background()

	redisClient, err := NewRedis(ctx, redisAddr, "", 0)
	if err != nil {
		t.Fatalf("failed to connect to redis: %v", err)
	}
	defer redisClient.Close()

	key := fmt.Sprintf("test-rate-limit-%d", time.Now().UnixNano())
	defer redisClient.Client.Del(ctx, rateLimitKey(key))

	const limit int64 = 3
	const window = time.Minute

	for i := int64(1); i <= limit; i++ {
		allowed, count, err := redisClient.Allow(ctx, key, limit, window)
		if err != nil {
			t.Fatalf("failed to check rate limit: %v", err)
		}

		if !allowed {
			t.Fatalf("expected request %d to be allowed", i)
		}

		if count != i {
			t.Fatalf("expected count %d, got %d", i, count)
		}
	}

	allowed, count, err := redisClient.Allow(ctx, key, limit, window)
	if err != nil {
		t.Fatalf("failed to check rate limit: %v", err)
	}

	if allowed {
		t.Fatal("expected request to be blocked after limit exceeded")
	}

	if count != limit+1 {
		t.Fatalf("expected count %d, got %d", limit+1, count)
	}
}
