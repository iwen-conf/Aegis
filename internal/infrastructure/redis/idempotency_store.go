package redis

import (
	"context"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

type IdempotencyStore struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewIdempotencyStore(ctx context.Context, redisURL string, ttl time.Duration) (*IdempotencyStore, error) {
	options, err := goredis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := goredis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	return &IdempotencyStore{
		client: client,
		ttl:    ttl,
	}, nil
}

func (s *IdempotencyStore) Get(ctx context.Context, scope, key string) (string, bool, error) {
	value, err := s.client.Get(ctx, idempotencyRedisKey(scope, key)).Result()
	if err == goredis.Nil {
		return "", false, nil
	}
	if err != nil {
		return "", false, err
	}
	return value, true, nil
}

func (s *IdempotencyStore) Save(ctx context.Context, scope, key, value string) error {
	return s.client.SetNX(ctx, idempotencyRedisKey(scope, key), value, s.ttl).Err()
}

func (s *IdempotencyStore) Close() error {
	return s.client.Close()
}

func idempotencyRedisKey(scope, key string) string {
	return fmt.Sprintf("aegis:idempotency:%s:%s", scope, key)
}
