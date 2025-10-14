package todo

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"sync"
	"time"

	"github.com/google/uuid"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrTitleTooLong    = errors.New("the title too long")
	ErrContentsTooLong = errors.New("the contents too long")
)

type Task struct {
	ID         uuid.UUID
	Title      string
	Contents   string
	Done       bool
	CreateTime time.Time
	UpdateTime time.Time
}

func (t *Task) Clone() *Task {
	clone := *t
	return &clone
}

type Server struct {
	mu    sync.RWMutex
	tasks map[uuid.UUID]*Task
}

func NewServer() *Server {
	return &Server{
		tasks: make(map[uuid.UUID]*Task),
	}
}

func (s *Server) Save(task *Task) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if task == nil {
		return nil
	}

	clone := task.Clone()
	if clone.CreateTime.IsZero() {
		clone.CreateTime = time.Now()
	}
	clone.UpdateTime = time.Now()

	s.tasks[clone.ID] = clone

	return nil
}

func (s *Server) Get(id uuid.UUID) (*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, fmt.Errorf("failed to get task (%s): %w", id.String(), ErrNotFound)
	}

	return task, nil
}

func (s *Server) List(limit int, filter func(task *Task) bool) ([]*Task, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	values := slices.SortedFunc(maps.Values(s.tasks), func(a, b *Task) int {
		if v := a.CreateTime.Compare(b.CreateTime); v != 0 {
			return v
		}

		if !a.UpdateTime.IsZero() && !b.UpdateTime.IsZero() {
			if v := a.UpdateTime.Compare(b.UpdateTime); v != 0 {
				return v
			}
		}

		switch {
		case !a.Done && b.Done:
			return -1
		case a.Done && !b.Done:
			return 1
		}

		if v := cmp.Compare(a.Title, b.Title); v != 0 {
			return v
		}

		return cmp.Compare(a.Contents, b.Contents)
	})

	var tasks []*Task
	for _, v := range values {
		if limit >= 0 && len(tasks) >= limit {
			break
		}

		if filter(v) {
			tasks = append(tasks, v.Clone())
		}
	}

	if len(tasks) == 0 {
		return nil, fmt.Errorf("failed to get tasks: %w", ErrNotFound)
	}

	return tasks, nil
}

func (s *Server) Delete(id uuid.UUID) (*Task, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	task, ok := s.tasks[id]
	if !ok {
		return nil, fmt.Errorf("failed to delete task (%s): %w", id.String(), ErrNotFound)
	}
	delete(s.tasks, id)

	return task.Clone(), nil
}
