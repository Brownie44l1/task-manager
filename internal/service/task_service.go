package service

import (
	"database/sql"
	"fmt"

	"github.com/Brownie44l1/task-manager/internal/model"
	"github.com/Brownie44l1/task-manager/internal/repo"
)

// Service interface defines the contract for task service operations
type Service interface {
	CreateTask(task *model.Task) error
	UpdateTask(task *model.Task) (model.Task, error)
	DeleteTask(id int) error
	GetByID(id int) (*model.Task, error)
	GetAllTasks(limit, offset int) ([]model.Task, error)
}

// TaskService implements the Service interface
type TaskService struct {
	repo repo.Repo
}

func NewService(repo repo.Repo) Service {
	return &TaskService{repo: repo}
}

func (s *TaskService) CreateTask(task *model.Task) error {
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

func (s *TaskService) UpdateTask(task *model.Task) (model.Task, error) {
	if task.Title == "" {
		return model.Task{}, fmt.Errorf("title cannot be blank")
	}

	_, err := s.repo.Get(task.ID)
	if err != nil {
		if err == sql.ErrNoRows {
			return model.Task{}, fmt.Errorf("task with ID %d not found", task.ID)
		}
		return model.Task{}, fmt.Errorf("task with ID %d not found: %w", task.ID, err)
	}

	result, err := s.repo.Update(task)
	if err != nil {
		return model.Task{}, fmt.Errorf("failed to update task in repository: %w", err)
	}
	return result, nil
}

func (s *TaskService) GetByID(id int) (*model.Task, error) {
	if id <= 0 {
		return nil, fmt.Errorf("ID must be a positive integer")
	}

	result, err := s.repo.Get(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task with ID %d not found", id)
		}
		return nil, fmt.Errorf("failed to get task ID %d: %w", id, err)
	}

	return result, nil
}

func (s *TaskService) GetAllTasks(limit, offset int) ([]model.Task, error) {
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

func (s *TaskService) DeleteTask(id int) error {
	_, err := s.repo.Get(id)
	if err != nil {
		if err == sql.ErrNoRows {
			return fmt.Errorf("task for ID %d does not exist", id)
		}
		return fmt.Errorf("task for ID %d does not exist: %w", id, err)
	}
	err = s.repo.Delete(id)
	if err != nil {
		return fmt.Errorf("failed to delete task ID %d: %w", id, err)
	}
	return nil
}