package postgresrepo

import (
	"context"
	"errors"

	"example.com/practice-11-architecture/internal/task"
	"gorm.io/gorm"
)

type Repo struct{ db *gorm.DB }

var _ task.Repository = (*Repo)(nil)

func New(db *gorm.DB) *Repo { return &Repo{db: db} }

func translate(err error) error {
	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		return task.ErrNotFound
	case errors.Is(err, gorm.ErrForeignKeyViolated):
		return task.ErrConflict
	default:
		return err
	}
}

func (r *Repo) Projects(ctx context.Context) ([]task.Project, error) {
	rows := make([]task.Project, 0)
	err := r.db.WithContext(ctx).Order("id ASC").Find(&rows).Error
	return rows, translate(err)
}
func (r *Repo) List(ctx context.Context, f task.Filter) ([]task.Task, error) {
	q := r.db.WithContext(ctx).Preload("Project").Order("id ASC")
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.ProjectID > 0 {
		q = q.Where("project_id = ?", f.ProjectID)
	}
	rows := make([]task.Task, 0)
	err := q.Find(&rows).Error
	return rows, translate(err)
}
func (r *Repo) Get(ctx context.Context, id int64) (task.Task, error) {
	var row task.Task
	err := r.db.WithContext(ctx).Preload("Project").First(&row, id).Error
	return row, translate(err)
}
func (r *Repo) Create(ctx context.Context, t task.Task) (task.Task, error) {
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.First(&t.Project, t.ProjectID).Error; err != nil {
			return err
		}
		return tx.Omit("Project").Create(&t).Error
	})
	return t, translate(err)
}
func (r *Repo) Update(ctx context.Context, t task.Task) (task.Task, error) {
	var row task.Task
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Model(&task.Task{}).Where("id = ?", t.ID).Updates(map[string]any{"title": t.Title, "status": t.Status, "priority": t.Priority})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		return tx.Preload("Project").First(&row, t.ID).Error
	})
	return row, translate(err)
}
func (r *Repo) Delete(ctx context.Context, id int64) error {
	res := r.db.WithContext(ctx).Delete(&task.Task{}, id)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return task.ErrNotFound
	}
	return nil
}
