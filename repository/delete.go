package repository

import (
	"context"
	"database/sql"
)

func DeleteTask(ctx context.Context, userID int64, task string, db *sql.DB) error {
	_, err := db.ExecContext(
		ctx,
		`DELETE FROM tasks WHERE user_id = $1 AND task = $2`,
		userID,
		task,
	)
	return err
}
