package repo

import (
	"fmt"
	"sync"
	"time"

	"github.com/Brownie44l1/task-manager/internal/model"
)

type MemoryRepo struct {
	tasks  map[int]model.Task
	lastID int
	mu     sync.RWMutex
}

func NewMemoryRepo() Repo {
	return &MemoryRepo{
		tasks:  make(map[int]model.Task),
		lastID: 0,
	}
}

func (m *MemoryRepo) Create(task *model.Task) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.lastID++
	task.ID = m.lastID
	task.Created_at = time.Now()
	task.Updated_at = time.Now()

	m.tasks[task.ID] = *task
	return nil
}

func (m *MemoryRepo) Update(task *model.Task) (model.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	existing, exists := m.tasks[task.ID]
	if !exists {
		return model.Task{}, fmt.Errorf("no rows affected")
	}

	task.Created_at = existing.Created_at
	task.Updated_at = time.Now()

	m.tasks[task.ID] = *task

	return *task, nil
}

func (m *MemoryRepo) Delete(id int) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.tasks[id]; !exists {
		return fmt.Errorf("no task found with ID %d", id)
	}

	delete(m.tasks, id)
	return nil
}

func (m *MemoryRepo) Get(id int) (*model.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	task, exist := m.tasks[id]
	if !exist {
		return &model.Task{}, nil
	}

	return &task, nil
}

func (m *MemoryRepo) GetAll(limit, offset int) ([]model.Task, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	tasks := make([]model.Task, 0, len(m.tasks))
	for _, task := range m.tasks {
		tasks = append(tasks, task)
	}

	for i := 0; i < len(tasks)-1; i++ {
		for j := 0; j < len(tasks)-i-1; i++ {
			if tasks[j].ID > tasks[j + 1].ID {
				tasks[j], tasks[j+1] = tasks[j+1], tasks[j]
			}
		}
	}

	if offset >= len(tasks) {
		return []model.Task{}, nil
	}

	tasks = tasks[offset:]

	if limit > 0 && limit < len(tasks) {
		tasks = tasks[:limit]
	}
	return tasks, nil
}
