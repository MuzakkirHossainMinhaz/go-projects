package store

import (
	"TasksAPI/internal/models"
	"errors"
	"sync"

	"github.com/google/uuid"
)

var ErrorNotFound = errors.New("not found")

type TaskStore struct {
	mu    sync.Mutex
	tasks map[string]models.Task
}

func CreateTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[string]models.Task),
	}
}

func (store *TaskStore) Create(task models.Task) models.Task {
	store.mu.Lock()
	defer store.mu.Unlock()

	id := uuid.NewString()
	task.ID = id
	store.tasks[id] = task

	return task
}

func (store *TaskStore) All() models.Tasks {
	store.mu.Lock()
	defer store.mu.Unlock()

	result := make(models.Tasks, 0, len(store.tasks))
	for _, task := range store.tasks {
		result = append(result, task)
	}

	return result
}

func (store *TaskStore) Get(id string) (models.Task, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	task, ok := store.tasks[id]
	if !ok {
		return models.Task{}, ErrorNotFound
	}

	return task, nil
}

func (store *TaskStore) Update(id string, task models.Task) (models.Task, error) {
	store.mu.Lock()
	defer store.mu.Unlock()

	if _, ok := store.tasks[id]; !ok {
		return models.Task{}, ErrorNotFound
	}

	task.ID = id
	store.tasks[id] = task

	return task, nil
}

func (store *TaskStore) UpdateStatus(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if _, ok := store.tasks[id]; !ok {
		return ErrorNotFound
	}

	task := store.tasks[id]
	task.Done = !task.Done
	store.tasks[id] = task

	return nil
}

func (store *TaskStore) Delete(id string) error {
	store.mu.Lock()
	defer store.mu.Unlock()

	if _, ok := store.tasks[id]; !ok {
		return ErrorNotFound
	}

	delete(store.tasks, id)

	return nil
}
