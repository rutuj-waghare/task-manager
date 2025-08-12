package main

import (
	"errors"
	"sync"
	"sync/atomic"
	"time"
)

var ErrNotFound = errors.New("task not found")

type TaskStore struct {
	mu     sync.RWMutex
	tasks  map[int64]*Task
	nextID int64
}

func NewTaskStore() *TaskStore {
	return &TaskStore{
		tasks: make(map[int64]*Task),
	}
}

func (s *TaskStore) Create(t *Task) int64 {
	id := atomic.AddInt64(&s.nextID, 1)
	now := time.Now()
	t.ID = id
	t.CreatedAt = now
	t.UpdatedAt = now

	s.mu.Lock()
	s.tasks[id] = t
	s.mu.Unlock()
	return id
}

func (s *TaskStore) GetAll() []*Task {
	s.mu.RLock()
	defer s.mu.RUnlock()

	out := make([]*Task, 0, len(s.tasks))
	for _, t := range s.tasks {
		c := *t
		out = append(out, &c)
	}
	return out
}

func (s *TaskStore) GetByID(id int64) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	t, ok := s.tasks[id]
	if !ok {
		return nil, ErrNotFound
	}
	c := *t
	return &c, nil
}

func (s *TaskStore) Delete(id int64) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.tasks[id]; !ok {
		return ErrNotFound
	}
	delete(s.tasks, id)
	return nil
}
