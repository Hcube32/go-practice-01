package task

import (
	"context"
	"errors"
	"strings"
)

var (
	ErrInvalid  = errors.New("invalid task fields")
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("related record unavailable")
)

type Filter struct {
	Status    string
	ProjectID int64 // 0: no filter
}

// Repository is defined by its consumer: the service.
type Repository interface {
	Projects(context.Context) ([]Project, error)
	List(context.Context, Filter) ([]Task, error)
	Get(context.Context, int64) (Task, error)
	Create(context.Context, Task) (Task, error)
	Update(context.Context, Task) (Task, error)
	Delete(context.Context, int64) error
}

type Service struct{ repo Repository }

func New(repo Repository) *Service { return &Service{repo: repo} }

func (s *Service) Projects(ctx context.Context) ([]Project, error) {
	return s.repo.Projects(ctx)
}

func validStatus(v string) bool { return v == "new" || v == "done" }

func (s *Service) List(ctx context.Context, f Filter) ([]Task, error) {
	if (f.Status != "" && !validStatus(f.Status)) || f.ProjectID < 0 {
		return nil, ErrInvalid
	}
	return s.repo.List(ctx, f)
}

func (s *Service) Get(ctx context.Context, id int64) (Task, error) {
	if id <= 0 {
		return Task{}, ErrInvalid
	}
	return s.repo.Get(ctx, id)
}

func validTitlePriority(t Task) bool { return t.Title != "" && t.Priority >= 1 && t.Priority <= 3 }

func (s *Service) Create(ctx context.Context, t Task) (Task, error) {
	// TODO: normalize input, apply business rules, and call the repository.
	t.Title = strings.TrimSpace(t.Title)

	if t.ProjectID <= 0 || t.Title == "" || t.Priority < 1 || t.Priority > 3 {
		return Task{}, ErrInvalid
	}

	t.Status = "new"
	t.ID = 0
	return s.repo.Create(ctx, t)
}

func (s *Service) Update(ctx context.Context, t Task) (Task, error) {
	t.Title = strings.TrimSpace(t.Title)
	if t.ID <= 0 || !validTitlePriority(t) || !validStatus(t.Status) {
		return Task{}, ErrInvalid
	}
	return s.repo.Update(ctx, Task{ID: t.ID, Title: t.Title, Priority: t.Priority, Status: t.Status})
}

func (s *Service) Delete(ctx context.Context, id int64) error {
	if id <= 0 {
		return ErrInvalid
	}
	return s.repo.Delete(ctx, id)
}
