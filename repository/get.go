package repository

import (
	"context"
	"database/sql"
	"log"
)

func GetTasks(ctx context.Context, userID int64, db *sql.DB) ([]string, error) {
	rows, err := db.QueryContext(ctx, `SELECT task FROM tasks WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var tasks []string
	for rows.Next() {
		var task string
		if err := rows.Scan(&task); err != nil {
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	log.Printf("task list received")
	return tasks, nil

}
