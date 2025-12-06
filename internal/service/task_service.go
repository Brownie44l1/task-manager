package service

import (
	"database/sql"
	"fmt"

	"github.com/Brownie44l1/task-manager/internal/model"
	"github.com/Brownie44l1/task-manager/internal/repo"
)

type Service struct {
	repo repo.Repo
}

func NewService(repo repo.Repo) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateTask(task *model.Task) error {
	if task.Title == "" {
		return fmt.Errorf("title cannot be blank")
	}

	if task.Description == "" {
		return fmt.Errorf("description cannot be blank")
	}

	err := s.repo.Create(task)
	if err != nil {
		return fmt.Errorf("failed to create task in repository: %w", err)
	}
	return nil
}

func (s *Service) UpdateTask(task *model.Task) (model.Task, error) {
	_, err := s.repo.Get(task.ID)
	if err != nil {
		return model.Task{}, fmt.Errorf("task with ID %d not found: %w", task.ID, err)
	}

	result, err := s.repo.Update(task)
	if err != nil {
		return model.Task{}, fmt.Errorf("failed to update task in repository: %w", err)
	}
	return result, nil
}

func (s *Service) GetByID(id int) (*model.Task, error) {
	if id <= 0  {
		return nil, fmt.Errorf("ID must be a positvive integer")
	}

	result, err :=s.repo.Get(id)
	if err != nil {
        if err == sql.ErrNoRows {
            return nil, fmt.Errorf("task with ID %d not found", id)
        }
        return nil, fmt.Errorf("failed to get task ID %d: %w", id, err)
    }

	return result, nil
}

func (s *Service) GetAllTasks(limit, offset int) ([]model.Task, error) {
	 if limit < 0 {
        return nil, fmt.Errorf("limit cannot be negative: %d", limit)
    }
    if offset < 0 {
        return nil, fmt.Errorf("offset cannot be negative: %d", offset)
    }

	result, err := s.repo.GetAll(limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to get all tasks: %w", err)
	}
	
	return result, nil
}

func (s *Service) DeleteTask(id int) error {
	_, err := s.repo.Get(id)
	if err != nil {
		return fmt.Errorf("task for ID %d, does not exist", id)
	}
	err = s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete task ID: %d", id)
	}
	return nil
}