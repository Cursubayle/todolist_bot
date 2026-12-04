package repository

import (
	"context"
	"database/sql"
	"log"
)

type Task struct {
	ID   int64
	Text string
}

func GetTasks(ctx context.Context, userID int64, db *sql.DB) ([]Task, error) {
	log.Printf("query tasks: user_id=%d", userID)
	rows, err := db.QueryContext(ctx, `SELECT id, task FROM tasks WHERE user_id = $1 ORDER BY id`, userID)
	if err != nil {
		log.Printf("query tasks failed: user_id=%d: %v", userID, err)
		return nil, err
	}
	defer rows.Close()
	var tasks []Task
	for rows.Next() {
		var task Task
		if err := rows.Scan(&task.ID, &task.Text); err != nil {
			log.Printf("scan task row failed: user_id=%d: %v", userID, err)
			return nil, err
		}
		tasks = append(tasks, task)
	}
	if err := rows.Err(); err != nil {
		log.Printf("iterate task rows failed: user_id=%d: %v", userID, err)
		return nil, err
	}

	log.Printf("tasks loaded: user_id=%d task_count=%d", userID, len(tasks))
	return tasks, nil

}
