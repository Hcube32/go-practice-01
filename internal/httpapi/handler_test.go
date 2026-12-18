package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"example.com/practice-11-architecture/internal/task"
)

type memoryRepo struct {
	task.Repository
	err   error
	calls int
}

func (f *memoryRepo) Get(_ context.Context, id int64) (task.Task, error) {
	f.calls++
	return task.Task{ID: id, Title: "Demo"}, f.err
}

func TestGetContract(t *testing.T) {
	for _, tc := range []struct {
		name, id    string
		err         error
		code, calls int
	}{
		{"ok", "7", nil, 200, 1},
		{"bad path", "abc", nil, 400, 0},
		{"not found", "7", task.ErrNotFound, 404, 1},
		{"conflict", "7", task.ErrConflict, 409, 1},
		{"internal", "7", errors.New("internal DB detail"), 500, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fake := &memoryRepo{err: tc.err}
			w := httptest.NewRecorder()
			r := httptest.NewRequest("GET", "/api/v1/tasks/"+tc.id, nil)
			New(task.New(fake)).ServeHTTP(w, r)
			if w.Code != tc.code || fake.calls != tc.calls || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
				t.Fatalf("code=%d calls=%d body=%s", w.Code, fake.calls, w.Body.String())
			}
			if tc.code == 200 {
				var result task.Task
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result.ID != 7 || result.Title != "Demo" {
					t.Fatalf("result=%+v err=%v", result, err)
				}
			} else {
				var result map[string]string
				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil || result["error"] == "" || strings.Contains(w.Body.String(), "internal DB detail") {
					t.Fatalf("body=%s err=%v", w.Body.String(), err)
				}
			}
		})
	}
}
