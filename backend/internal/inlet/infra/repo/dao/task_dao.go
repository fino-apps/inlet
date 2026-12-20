package dao

import (
	"context"
	"errors"
	"fmt"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	pmodel "github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/model/sqlite"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/db"
	"gorm.io/gorm"
)

//go:generate mockgen -destination=mocks/task_dao.go -package=mocks . ITaskDao
type ITaskDao interface {
	Get(ctx context.Context, id model.TaskID, opts ...db.Option) (*pmodel.Task, error)
	List(ctx context.Context, filter model.TaskFilter, afterID model.TaskID, limit int, opts ...db.Option) ([]*pmodel.Task, error)
	Count(ctx context.Context, filter model.TaskFilter, opts ...db.Option) (int64, error)
	Create(ctx context.Context, record *pmodel.Task, opts ...db.Option) (model.TaskID, error)
	Update(ctx context.Context, id model.TaskID, fields map[string]interface{}, opts ...db.Option) error
	Delete(ctx context.Context, id model.TaskID, opts ...db.Option) error
}

type TaskDaoImpl struct {
	p db.Provider
}

func NewTaskDaoImpl(p db.Provider) ITaskDao {
	return &TaskDaoImpl{
		p: p,
	}
}

func AutoMigrateTask(provider db.Provider) error {
	if provider == nil {
		return fmt.Errorf("db provider is nil")
	}

	gdb := provider.NewSession(context.Background())
	if gdb == nil {
		return fmt.Errorf("gorm DB is nil")
	}

	if err := gdb.AutoMigrate(&pmodel.Task{}); err != nil {
		return fmt.Errorf("auto migrate task model: %w", err)
	}

	return nil
}

func (m *TaskDaoImpl) baseQuery(ctx context.Context, opts ...db.Option) *gorm.DB {
	tx := m.p.NewSession(ctx, opts...).Model(&pmodel.Task{})
	return tx
}

func (m *TaskDaoImpl) Get(ctx context.Context, id model.TaskID, opts ...db.Option) (*pmodel.Task, error) {
	record := &pmodel.Task{}
	err := m.baseQuery(ctx, opts...).First(record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, core.NewNotFoundError("task %s not found", id)
	}
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (m *TaskDaoImpl) Create(ctx context.Context, record *pmodel.Task, opts ...db.Option) (model.TaskID, error) {
	result := m.p.NewSession(ctx, opts...).Create(record)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return "", core.NewAlreadyExistsError("task already exists")
	}
	if result.Error != nil {
		return "", result.Error
	}
	return record.ID, nil
}

func (m *TaskDaoImpl) filteredQuery(ctx context.Context, filter model.TaskFilter, opts ...db.Option) *gorm.DB {
	tx := m.baseQuery(ctx, opts...)
	if len(filter.IDs) > 0 {
		tx = tx.Where("id in ?", filter.IDs)
	}
	return tx
}

func (m *TaskDaoImpl) List(ctx context.Context, filter model.TaskFilter, afterID model.TaskID, limit int, opts ...db.Option) ([]*pmodel.Task, error) {
	var records []*pmodel.Task
	tx := m.filteredQuery(ctx, filter, opts...)
	tx = tx.Order("id DESC")
	if afterID != "" {
		tx = tx.Where("id < ?", afterID)
	}
	if limit > 0 {
		tx = tx.Limit(limit)
	}
	if err := tx.Find(&records).Error; err != nil {
		return nil, err
	}

	return records, nil
}

func (m *TaskDaoImpl) Count(ctx context.Context, filter model.TaskFilter, opts ...db.Option) (int64, error) {
	tx := m.filteredQuery(ctx, filter, opts...)
	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (m *TaskDaoImpl) Update(ctx context.Context, id model.TaskID, fields map[string]interface{}, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Updates(fields)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return core.NewAlreadyExistsError("task already exists")
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("task %s not found", id)
	}
	return nil
}

func (m *TaskDaoImpl) Delete(ctx context.Context, id model.TaskID, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Delete(&pmodel.Task{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("task %s not found", id)
	}
	return nil
}
