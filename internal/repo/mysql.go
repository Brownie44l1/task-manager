package repo

import (
	"fmt"

	"github.com/Brownie44l1/task-manager/internal/model"
	"github.com/jmoiron/sqlx"
)

type MysqlRepo struct {
	db *sqlx.DB
}

func NewMySQLRepo(db *sqlx.DB) Repo {
	return &MysqlRepo{db: db}
}

func (r *MysqlRepo) Create(task *model.Task) error {
	query := `INSERT INTO tasks (title, description, status) VALUES (?,?,?)`

	result, err := r.db.Exec(query, task.Title, task.Description, task.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	task.ID = int(id)
	query = `SELECT created_at, updated_at FROM tasks WHERE id = ?`
	return r.db.QueryRow(query, task.ID).Scan(&task.Created_at, &task.Updated_at)
}

func (r *MysqlRepo) Update(task *model.Task) (model.Task, error) {
	var updatedTask model.Task
	query := `UPDATE tasks SET title = ?, description = ?, updated_at = NOW() WHERE id = ?`

	result, err := r.db.Exec(query, task.Title, task.Description, task.Status)
	if err != nil {
		return model.Task{}, err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return model.Task{}, err
	}

	if rows == 0 {
		return model.Task{}, fmt.Errorf("no rows affected")
	}

	query = `SELECT id, title, description, status, created_at, updated_at FROM tasks WHERE id = ?`
	err = r.db.QueryRow(query, task.ID).Scan(
		&updatedTask.ID,
		&updatedTask.Title,
		&updatedTask.Description,
		&updatedTask.Status,
		&updatedTask.Created_at,
		&updatedTask.Updated_at,
	)

	return updatedTask, err
}

func (r *MysqlRepo) Delete(id int) error {
	query := `DELETE FROM task WHERE id = ?`

	result, err := r.db.Exec(query, id)
	if err != nil {
		return err
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows after delete: %w", err)
	}

	if rows == 0 {
		return fmt.Errorf("no task found with ID %d", id)
	}
	return nil
}

func (r *MysqlRepo) Get(id int) (*model.Task, error) {
	var task model.Task
	query := `SELECT title, description, status, created_at, updated_at WHERE id = ?`

	err := r.db.Get(task, query, id)
	if err != nil {
		return &model.Task{}, err
	}

	return &task, nil
}

func (r *MysqlRepo) GetAll(limit int, offset int) ([]model.Task, error) {
	var tasks []model.Task
	query := `SELECT title, description, status, created_at, updated_at ORDER BY id ASC LIMIT ? OFFSET ?`

	err := r.db.Select(tasks, query, limit, offset)
	if err != nil {
		return []model.Task{}, err
	}

	return tasks, nil
}
