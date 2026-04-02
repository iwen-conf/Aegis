package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	goredis "github.com/redis/go-redis/v9"

	"gitea.ezer.heiyu.space/iwen-conf/Aegis/internal/domain"
)

type CheckpointStore struct {
	client *goredis.Client
	ttl    time.Duration
}

func NewCheckpointStore(ctx context.Context, redisURL string, ttl time.Duration) (*CheckpointStore, error) {
	options, err := goredis.ParseURL(redisURL)
	if err != nil {
		return nil, err
	}

	client := goredis.NewClient(options)
	if err := client.Ping(ctx).Err(); err != nil {
		_ = client.Close()
		return nil, err
	}

	return &CheckpointStore{
		client: client,
		ttl:    ttl,
	}, nil
}

func (s *CheckpointStore) Save(ctx context.Context, checkpoint *domain.ReviewCheckpoint) error {
	payload, err := marshalCheckpoint(checkpoint)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, redisKey(checkpoint.CheckpointID), payload, s.ttl).Err()
}

func (s *CheckpointStore) Get(ctx context.Context, checkpointID string) (*domain.ReviewCheckpoint, error) {
	payload, err := s.client.Get(ctx, redisKey(checkpointID)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domain.ErrCheckpointNotFound
		}
		return nil, err
	}
	return unmarshalCheckpoint(payload)
}

func (s *CheckpointStore) Delete(ctx context.Context, checkpointID string) error {
	return s.client.Del(ctx, redisKey(checkpointID)).Err()
}

func (s *CheckpointStore) Close() error {
	return s.client.Close()
}

func redisKey(checkpointID string) string {
	return fmt.Sprintf("aegis:checkpoint:%s", checkpointID)
}

func marshalCheckpoint(checkpoint *domain.ReviewCheckpoint) ([]byte, error) {
	return json.Marshal(checkpoint)
}

func unmarshalCheckpoint(payload []byte) (*domain.ReviewCheckpoint, error) {
	var checkpoint domain.ReviewCheckpoint
	if err := json.Unmarshal(payload, &checkpoint); err != nil {
		return nil, err
	}
	return &checkpoint, nil
}
