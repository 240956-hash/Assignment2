package store

import (
	"sync"

	"github.com/AktotyOmar240956/Assignment2/internal/model"
)

type TaskStore struct {
	mu    sync.Mutex
	tasks map[string]*model.Task
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[string]*model.Task),
	}
}

func (s *TaskStore) Add(task *model.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tasks[task.ID] = task
}

func (s *TaskStore) UpdateStatus(id string, status model.TaskStatus) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if task, ok := s.tasks[id]; ok {
		task.Status = status
	}
}

func (s *TaskStore) GetAll() []*model.Task {
	s.mu.Lock()
	defer s.mu.Unlock()

	result := make([]*model.Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		result = append(result, t)
	}
	return result
}

func (s *TaskStore) GetByID(id string) (*model.Task, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	return task, ok
}
