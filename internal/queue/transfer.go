package queue

import (
	"context"
	"encoding/json"

	"github.com/redis/go-redis/v9"
)

type TransferJob struct {
	TransferID string `json:"transfer_id"`
}

func EnqueueTransfer(ctx context.Context, rdb *redis.Client, key string, job TransferJob) error {
	b, err := json.Marshal(job)
	if err != nil {
		return err
	}
	return rdb.RPush(ctx, key, b).Err()
}

func BlockingPopTransfer(ctx context.Context, rdb *redis.Client, key string) (*TransferJob, error) {
	res, err := rdb.BLPop(ctx, 0, key).Result()
	if err != nil {
		return nil, err
	}
	if len(res) < 2 {
		return nil, nil
	}
	var job TransferJob
	if err := json.Unmarshal([]byte(res[1]), &job); err != nil {
		return nil, err
	}
	return &job, nil
}

func QueueDepth(ctx context.Context, rdb *redis.Client, key string) (int64, error) {
	return rdb.LLen(ctx, key).Result()
}
