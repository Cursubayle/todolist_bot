package repository

import (
	"context"
	"database/sql"
	"log"
)

func DeleteTask(ctx context.Context, userID, taskID int64, db *sql.DB) error {
	log.Printf("delete task in database: user_id=%d task_id=%d", userID, taskID)
	_, err := db.ExecContext(
		ctx,
		`DELETE FROM tasks WHERE user_id = $1 AND id = $2`,
		userID,
		taskID,
	)
	if err != nil {
		log.Printf("database task deletion failed: user_id=%d task_id=%d: %v", userID, taskID, err)
	}
	return err
}
