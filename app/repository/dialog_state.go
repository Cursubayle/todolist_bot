package repository

import (
	"context"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/redis/go-redis/v9"
)

const dialogStateTTL = 30 * time.Minute

func SetDialogState(ctx context.Context, client *redis.Client, userID int64, state string) error {
	log.Printf("save dialog state: user_id=%d state=%q", userID, state)
	err := client.Set(ctx, dialogStateKey(userID), state, dialogStateTTL).Err()
	if err != nil {
		log.Printf("save dialog state failed: user_id=%d: %v", userID, err)
	}
	return err
}

func GetDialogState(ctx context.Context, client *redis.Client, userID int64) (string, error) {
	log.Printf("read dialog state: user_id=%d", userID)
	state, err := client.Get(ctx, dialogStateKey(userID)).Result()
	if errors.Is(err, redis.Nil) {
		log.Printf("dialog state not found: user_id=%d", userID)
		return "", nil
	}
	if err != nil {
		log.Printf("read dialog state failed: user_id=%d: %v", userID, err)
	}
	return state, err
}

func DeleteDialogState(ctx context.Context, client *redis.Client, userID int64) error {
	log.Printf("delete dialog state: user_id=%d", userID)
	err := client.Del(ctx, dialogStateKey(userID)).Err()
	if err != nil {
		log.Printf("delete dialog state failed: user_id=%d: %v", userID, err)
	}
	return err
}

func dialogStateKey(userID int64) string {
	return fmt.Sprintf("todolist:dialog:%d", userID)
}
