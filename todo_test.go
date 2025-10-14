package todo

import (
	"errors"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/google/uuid"
)

func TestServer_Save(t *testing.T) {
	t.Parallel()

	newTask := &Task{
		ID:       uuid.New(),
		Title:    "Test Task",
		Contents: "Test Contents",
	}
	taskWithCreateTime := &Task{
		ID:         uuid.New(),
		Title:      "Test Task",
		Contents:   "Test Contents",
		CreateTime: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
	}

	cases := map[string]*Task{
		"new task":                      newTask,
		"nil task":                      nil,
		"task with existing CreateTime": taskWithCreateTime,
	}

	for name, task := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := NewServer()
			if err := s.Save(task); err != nil {
				t.Fatalf("Save() error = %v", err)
			}

			if task == nil {
				return
			}

			got, err := s.Get(task.ID)
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}

			opts := cmpopts.IgnoreFields(Task{}, "CreateTime", "UpdateTime")
			if diff := cmp.Diff(task, got, opts); diff != "" {
				t.Errorf("Task mismatch (-want +got):\n%s", diff)
			}

			if got.CreateTime.IsZero() {
				t.Error("CreateTime should not be zero")
			}
			if got.UpdateTime.IsZero() {
				t.Error("UpdateTime should not be zero")
			}
		})
	}
}

func TestServer_Get(t *testing.T) {
	t.Parallel()

	s := NewServer()
	task := &Task{
		ID:       uuid.New(),
		Title:    "Test Task",
		Contents: "Test Contents",
	}
	s.Save(task)

	cases := map[string]struct {
		id      uuid.UUID
		wantErr bool
	}{
		"existing task":     {task.ID, false},
		"non-existing task": {uuid.New(), true},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := s.Get(tt.id)
			if tt.wantErr {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("Get() error = %v, want ErrNotFound", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Get() error = %v", err)
			}

			opts := cmpopts.IgnoreFields(Task{}, "CreateTime", "UpdateTime")
			if diff := cmp.Diff(task, got, opts); diff != "" {
				t.Errorf("Task mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServer_Delete(t *testing.T) {
	t.Parallel()

	cases := map[string]struct {
		id      uuid.UUID
		wantErr bool
	}{
		"existing task":     {uuid.Nil, false},
		"non-existing task": {uuid.New(), true},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			s := NewServer()
			task := &Task{
				ID:       uuid.New(),
				Title:    "Test Task",
				Contents: "Test Contents",
			}
			s.Save(task)

			id := tt.id
			if tt.id == uuid.Nil {
				id = task.ID
			}

			got, err := s.Delete(id)
			if tt.wantErr {
				if !errors.Is(err, ErrNotFound) {
					t.Errorf("Delete() error = %v, want ErrNotFound", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Delete() error = %v", err)
			}

			opts := cmpopts.IgnoreFields(Task{}, "CreateTime", "UpdateTime")
			if diff := cmp.Diff(task, got, opts); diff != "" {
				t.Errorf("Task mismatch (-want +got):\n%s", diff)
			}

			_, err = s.Get(id)
			if !errors.Is(err, ErrNotFound) {
				t.Errorf("Get() after Delete() should return ErrNotFound, got %v", err)
			}
		})
	}
}

func filterAll(task *Task) bool {
	return true
}

func filterDone(task *Task) bool {
	return task.Done
}

func filterNotDone(task *Task) bool {
	return !task.Done
}

func TestServer_List(t *testing.T) {
	t.Parallel()

	s := NewServer()
	task1 := &Task{
		ID:       uuid.New(),
		Title:    "Task 1",
		Contents: "Contents 1",
	}
	task2 := &Task{
		ID:       uuid.New(),
		Title:    "Task 2",
		Contents: "Contents 2",
		Done:     true,
	}
	s.Save(task1)
	time.Sleep(time.Millisecond)
	s.Save(task2)

	wantAll := []*Task{task1, task2}
	wantOne := []*Task{task1}
	wantDone := []*Task{task2}
	wantNotDone := []*Task{task1}

	cases := map[string]struct {
		limit  int
		filter func(task *Task) bool
		want   []*Task
	}{
		"all tasks":      {-1, filterAll, wantAll},
		"with limit":     {1, filterAll, wantOne},
		"done tasks":     {-1, filterDone, wantDone},
		"not done tasks": {-1, filterNotDone, wantNotDone},
	}

	for name, tt := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got, err := s.List(tt.limit, tt.filter)
			if err != nil {
				t.Fatalf("List() error = %v", err)
			}

			opts := cmpopts.IgnoreFields(Task{}, "CreateTime", "UpdateTime")
			if diff := cmp.Diff(tt.want, got, opts); diff != "" {
				t.Errorf("Task list mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestServer_List_Empty(t *testing.T) {
	t.Parallel()

	s := NewServer()
	_, err := s.List(-1, filterAll)
	if !errors.Is(err, ErrNotFound) {
		t.Errorf("List() on empty server should return ErrNotFound, got %v", err)
	}
}

func TestTask_Clone(t *testing.T) {
	t.Parallel()

	original := &Task{
		ID:         uuid.New(),
		Title:      "Test Task",
		Contents:   "Test Contents",
		Done:       true,
		CreateTime: time.Now(),
		UpdateTime: time.Now(),
	}
	clone := original.Clone()

	if clone == original {
		t.Error("Clone() should return a different pointer")
	}

	if diff := cmp.Diff(original, clone); diff != "" {
		t.Errorf("Clone mismatch (-want +got):\n%s", diff)
	}
}
