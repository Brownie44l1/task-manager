package repo

import (
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"time"

	"github.com/Brownie44l1/task-manager/internal/model"
)

type FileRepo struct {
	filePath string
	mu       sync.RWMutex
}

type FileStorage struct {
	Tasks      []model.Task `json:"tasks"`
	LastID     int          `json:"last_id"`
	LastUpdate time.Time    `json:"last_update"`
}

func NewFileRepo(filePath string) (Repo, error) {
	repo := &FileRepo{
		filePath: filePath,
	}

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		initialData := FileStorage{
			Tasks: []model.Task{},
			LastID: 0,
			LastUpdate: time.Now(),
		}
		if err := repo.writeData(initialData); err != nil {
			return nil, fmt.Errorf("failed to initialize file: %w", err)
		}
	}
	return repo, nil
}

func (r *FileRepo) writeData(storage FileStorage) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	storage.LastUpdate = time.Now()

	data, err := json.MarshalIndent(storage, "", "	")
	if err != nil {
		return err
	}

	return os.WriteFile(r.filePath, data, 0644)
}

func (r *FileRepo) readData() (FileStorage, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	data, err := os.ReadFile(r.filePath)
	if err != nil {
		return FileStorage{}, err
	}

	var storage FileStorage
	if err := json.Unmarshal(data, &storage); err != nil {
		return FileStorage{}, err
	}

	return storage, nil
}

func (r *FileRepo) Create(task *model.Task) error {
	storage, err := r.readData()
	if err != nil {
		return err
	}

	storage.LastID++
	task.ID = storage.LastID
	task.Created_at = time.Now()
	task.Updated_at = time.Now()

	storage.Tasks = append(storage.Tasks, *task)
	return r.writeData(storage)
}

func (r *FileRepo) Update(task *model.Task) (model.Task, error) {
	storage, err := r.readData()
	if err != nil {
		return model.Task{}, err
	}

	found := false
	for i, t := range storage.Tasks {
		if t.ID == task.ID {
			task.Created_at = t.Created_at
			task.Updated_at = time.Now()
			storage.Tasks[i] = *task
			found = true
			break
		}
	}

	if !found {
		return  model.Task{}, fmt.Errorf("no rows affected")
	}

	if err := r.writeData(storage); err != nil {
		return model.Task{}, err
	}
	return *task, nil
}

func (r *FileRepo) Delete(id int) error {
	storage, err := r.readData()
	if err != nil {
		return err
	}

	found := false
	newTasks := []model.Task{}
	for _, t := range storage.Tasks {
		if t.ID == id {
			found = true
			continue
		}
		newTasks = append(newTasks, t)
	}

	if !found {
		return fmt.Errorf("no tasks found with ID %d", id)
	}

	storage.Tasks = newTasks
	return r.writeData(storage)
}

func (r *FileRepo) Get(id int) (*model.Task, error) {
	storage, err := r.readData()
	if err != nil {
		return &model.Task{}, err
	}

	for _, task := range storage.Tasks {
		if task.ID == id {
			return &task, nil
		}
	}

	return nil, fmt.Errorf("task not found")
}

func (r *FileRepo) GetAll(limit, offset int) ([]model.Task, error) {
	storage, err := r.readData()
	if err != nil {
		return nil, err
	}

	if offset >= len(storage.Tasks) {
		return []model.Task{}, nil
	}

	tasks := storage.Tasks[offset:]

	if limit > 0 && limit < len(tasks) {
		tasks = tasks[:limit]
	}
	return tasks, nil
}