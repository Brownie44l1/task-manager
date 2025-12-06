package repo

import (
	"fmt"
	"log"

	"github.com/Brownie44l1/task-manager/internal/model"
	"github.com/jmoiron/sqlx"
)

type Repo struct {
	db *sqlx.DB
}

func NewRepo (db *sqlx.DB) *Repo {
	return &Repo{db: db}
}

func (r *Repo) Create(task *model.Task) error {
	query := `
			INSERT into tasks (title, description, status)
			VALUES ($1, $2, $3)
			RETURNING id`
	return r.db.QueryRow(query, task.Title, task.Description, task.Status).Scan(&task.ID)
}

func (r *Repo) Update(task *model.Task) (model.Task, error) {
	var updatedTask model.Task
	query := `
			UPDATE tasks 
			SET title = $1, description = $2, status = $3
			WHERE id = $4
			RETURNING id, title, description, status`
	err := r.db.QueryRow(query, task.Title, task.Description, task.Status, task.ID).Scan(&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status)

	return updatedTask, err
}

func (r *Repo) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		log.Printf("error deleting task of ID %d: %v", id, err)
	}
	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows after delete: %w", err)
	}

	if rowsAffected == 0 {
		return fmt.Errorf("no task found with ID %d", id)
	}
	return nil
}

func (r *Repo) Get(id int) (*model.Task, error) {
	var task model.Task
	query := `SELECT title, description, status FROM tasks WHERE id = $1`
	err := r.db.Get(&task, query, id)
	if err != nil {
		log.Printf("error getting task by ID %d: %v", id, err)
		return nil, err
	}
	return &task, nil
}

func (r *Repo) GetAll(limit, offset int) ([]model.Task, error) {
	var tasks []model.Task
	query := `SELECT id, title, description, status FROM tasks ORDER BY id ASC LIMIT $1 OFFSET $2`
	err := r.db.Select(&tasks, query, limit, offset)
	if err != nil {
		log.Printf("Error getting all blogs with limit %d offset %d: %v", limit, offset, err)
		return nil, err
	}
	return tasks, nil
}
