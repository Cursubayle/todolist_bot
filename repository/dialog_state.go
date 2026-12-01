package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const dialogStateTTL = 30 * time.Minute

func SetDialogState(ctx context.Context, client *redis.Client, userID int64, state string) error {
	return client.Set(ctx, dialogStateKey(userID), state, dialogStateTTL).Err()
}

func GetDialogState(ctx context.Context, client *redis.Client, userID int64) (string, error) {
	state, err := client.Get(ctx, dialogStateKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		return "", nil
	}
	return state, err
}

func DeleteDialogState(ctx context.Context, client *redis.Client, userID int64) error {
	return client.Del(ctx, dialogStateKey(userID)).Err()
}

func dialogStateKey(userID int64) string {
	return fmt.Sprintf("todolist:dialog:%d", userID)
}
