package redis

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
	return s.client.Set(ctx, metadataRedisKey(checkpoint.CheckpointID), payload, s.ttl).Err()
}

func (s *CheckpointStore) Get(ctx context.Context, checkpointID, scopeID string) (*domain.ReviewCheckpoint, error) {
	payload, err := s.client.Get(ctx, metadataRedisKey(checkpointID)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, domain.ErrCheckpointNotFound
		}
		return nil, err
	}
	checkpoint, err := unmarshalCheckpoint(payload)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(checkpoint.ScopeID) != strings.TrimSpace(scopeID) {
		return nil, domain.ErrCheckpointMismatch
	}
	return checkpoint, nil
}

func (s *CheckpointStore) GetGraph(ctx context.Context, checkpointID string) ([]byte, bool, error) {
	payload, err := s.client.Get(ctx, graphRedisKey(checkpointID)).Bytes()
	if err != nil {
		if errors.Is(err, goredis.Nil) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return payload, true, nil
}

func (s *CheckpointStore) SetGraph(ctx context.Context, checkpointID string, checkpoint []byte) error {
	return s.client.Set(ctx, graphRedisKey(checkpointID), checkpoint, s.ttl).Err()
}

func (s *CheckpointStore) Delete(ctx context.Context, checkpointID string) error {
	return s.client.Del(ctx, metadataRedisKey(checkpointID), graphRedisKey(checkpointID)).Err()
}

func (s *CheckpointStore) Close() error {
	return s.client.Close()
}

func metadataRedisKey(checkpointID string) string {
	return fmt.Sprintf("aegis:checkpoint:meta:%s", checkpointID)
}

func graphRedisKey(checkpointID string) string {
	return fmt.Sprintf("aegis:checkpoint:graph:%s", checkpointID)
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
