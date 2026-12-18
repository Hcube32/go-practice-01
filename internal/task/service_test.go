package task

import (
	"context"
	"errors"
	"testing"
)

// Embedding exposes the unused methods; accidental use of one fails the test.
type createRepo struct {
	Repository
	calls int
	input Task
	err   error
}

func (f *createRepo) Create(_ context.Context, t Task) (Task, error) {
	f.calls++
	f.input = t
	t.ID = 42
	return t, f.err
}

func TestCreate(t *testing.T) {
	for _, tc := range []struct {
		name      string
		in        Task
		wantCalls int
		wantErr   error
	}{
		{"whitespace", Task{ProjectID: 1, Title: " \t", Priority: 1}, 0, ErrInvalid},
		{"priority zero", Task{ProjectID: 1, Title: "Task", Priority: 0}, 0, ErrInvalid},
		{"priority four", Task{ProjectID: 1, Title: "Task", Priority: 4}, 0, ErrInvalid},
		{"invalid project", Task{Title: "Task", Priority: 1}, 0, ErrInvalid},
		{"normalizes", Task{ID: 99, ProjectID: 1, Title: " Task ", Priority: 3, Status: "done"}, 1, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &createRepo{}
			got, err := New(repo).Create(context.Background(), tc.in)
			if !errors.Is(err, tc.wantErr) || repo.calls != tc.wantCalls {
				t.Fatalf("calls=%d err=%v", repo.calls, err)
			}
			if tc.wantErr == nil && (got.ID != 42 || repo.input.Title != "Task" || repo.input.Status != "new" || repo.input.ID != 0) {
				t.Fatalf("row=%+v input=%+v", got, repo.input)
			}
		})
	}
}

func TestCreatePropagatesRepositoryError(t *testing.T) {
	repo := &createRepo{err: ErrNotFound}
	_, err := New(repo).Create(context.Background(), Task{ProjectID: 1, Title: "Task", Priority: 1})
	if !errors.Is(err, ErrNotFound) {
		t.Fatal(err)
	}
}
