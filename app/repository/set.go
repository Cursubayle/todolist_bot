package repository

import (
	"context"
	"database/sql"
	"log"
)

func SetTask(ctx context.Context, userID int64, task string, db *sql.DB) error {
	log.Printf("insert task: user_id=%d", userID)
	_, err := db.ExecContext(
		ctx,
		`INSERT INTO tasks (user_id, task) VALUES ($1, $2)`,
		userID,
		task,
	)
	if err != nil {
		log.Printf("insert task failed: user_id=%d: %v", userID, err)
	}
	return err
}
