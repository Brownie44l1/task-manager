package repo

import (
	"fmt"

	"github.com/Brownie44l1/task-manager/internal/model"
	"github.com/jmoiron/sqlx"
)

// Repo interface defines the contract for task repository operations
type Repo interface {
	Create(task *model.Task) error
	Update(task *model.Task) (model.Task, error)
	Delete(id int) error
	Get(id int) (*model.Task, error)
	GetAll(limit, offset int) ([]model.Task, error)
}

// TaskRepo implements the Repo interface
type TaskRepo struct {
	db *sqlx.DB
}

func NewRepo(db *sqlx.DB) Repo {
	return &TaskRepo{db: db}
}

func (r *TaskRepo) Create(task *model.Task) error {
	query := `
			INSERT into tasks (title, description, status)
			VALUES ($1, $2, $3)
			RETURNING id, created_at, updated_at`
	return r.db.QueryRow(query, task.Title, task.Description, task.Status).Scan(&task.ID, &task.Created_at, &task.Updated_at)
}

func (r *TaskRepo) Update(task *model.Task) (model.Task, error) {
	var updatedTask model.Task
	query := `
			UPDATE tasks 
			SET title = $1, description = $2, status = $3
			WHERE id = $4
			RETURNING id, title, description, status, created_at, updated_at`
	err := r.db.QueryRow(query, task.Title, task.Description, task.Status, task.ID).Scan(&updatedTask.ID, &updatedTask.Title, &updatedTask.Description, &updatedTask.Status, &updatedTask.Created_at, &updatedTask.Updated_at)

	return updatedTask, err
}

func (r *TaskRepo) Delete(id int) error {
	query := `DELETE FROM tasks WHERE id = $1`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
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

func (r *TaskRepo) Get(id int) (*model.Task, error) {
	var task model.Task
	query := `SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id = $1`
	err := r.db.Get(&task, query, id)
	if err != nil {
		return nil, err
	}
	return &task, nil
}

func (r *TaskRepo) GetAll(limit, offset int) ([]model.Task, error) {
	var tasks []model.Task
	query := `SELECT id, title, description, status, created_at, updated_at FROM tasks ORDER BY id ASC LIMIT $1 OFFSET $2`
	err := r.db.Select(&tasks, query, limit, offset)
	if err != nil {
		return nil, err
	}
	return tasks, nil
}