package repo

import (
	"fmt"

	"github.com/Brownie44l1/task-manager/config"
	"github.com/Brownie44l1/task-manager/internal/model"
	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
)

type Repo interface {
	Create(task *model.Task) error
	Update(task *model.Task) (model.Task, error)
	Delete(id int) error
	Get(id int) (*model.Task, error)
	GetAll(limit, offset int) ([]model.Task, error)
}

func NewRepository(cfg *config.Config) (Repo, error) {
	switch cfg.StorageType {
	case "postgres":
		db, err := sqlx.Connect("postgres", cfg.DatabaseURL)
		if err != nil {
			return nil, fmt.Errorf("postgres connection failed: %w", err)
		}
		return NewPostgresRepo(db), nil

	case "file":
		return NewFileRepo(cfg.FilePath)

	/*case "mysql":
		db, err := sqlx.Connect("mysql", cfg.MySQLURL)
		if err != nil {
			return nil, fmt.Errorf("mysql connection failed: %w", err)
		}
		return NewMySQLRepo(db), nil */

	case "memory":
		return NewMemoryRepo(), nil

	default:
		return nil, fmt.Errorf("unknown storage type: %s", cfg.StorageType)
	}
}
