package repository

import (
	"context"
	"database/sql"
)

func SetTask(ctx context.Context, userID int64, task string, db *sql.DB) error {
	_, err := db.ExecContext(
		ctx,
		`INSERT INTO tasks (user_id, task) VALUES ($1, $2)`,
		userID,
		task,
	)
	return err
}
