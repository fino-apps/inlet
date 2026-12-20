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

//go:generate mockgen -destination=mocks/transfer_dao.go -package=mocks . ITransferDao
type ITransferDao interface {
	Get(ctx context.Context, id model.TransferID, opts ...db.Option) (*pmodel.Transfer, error)
	List(ctx context.Context, filter model.TransferFilter, afterID model.TransferID, limit int, opts ...db.Option) ([]*pmodel.Transfer, error)
	Count(ctx context.Context, filter model.TransferFilter, opts ...db.Option) (int64, error)
	Create(ctx context.Context, record *pmodel.Transfer, opts ...db.Option) (model.TransferID, error)
	Update(ctx context.Context, id model.TransferID, fields map[string]interface{}, opts ...db.Option) error
	Delete(ctx context.Context, id model.TransferID, opts ...db.Option) error
}

type TransferDaoImpl struct {
	p db.Provider
}

func NewTransferDaoImpl(p db.Provider) ITransferDao {
	return &TransferDaoImpl{
		p: p,
	}
}

func AutoMigrateTransfer(provider db.Provider) error {
	if provider == nil {
		return fmt.Errorf("db provider is nil")
	}

	gdb := provider.NewSession(context.Background())
	if gdb == nil {
		return fmt.Errorf("gorm DB is nil")
	}

	if err := gdb.AutoMigrate(&pmodel.Transfer{}); err != nil {
		return fmt.Errorf("auto migrate transfer model: %w", err)
	}

	return nil
}

func (m *TransferDaoImpl) baseQuery(ctx context.Context, opts ...db.Option) *gorm.DB {
	tx := m.p.NewSession(ctx, opts...).Model(&pmodel.Transfer{})
	return tx
}

func (m *TransferDaoImpl) Get(ctx context.Context, id model.TransferID, opts ...db.Option) (*pmodel.Transfer, error) {
	record := &pmodel.Transfer{}
	err := m.baseQuery(ctx, opts...).First(record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, core.NewNotFoundError("transfer %s not found", id)
	}
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (m *TransferDaoImpl) Create(ctx context.Context, record *pmodel.Transfer, opts ...db.Option) (model.TransferID, error) {
	result := m.p.NewSession(ctx, opts...).Create(record)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return "", core.NewAlreadyExistsError("transfer already exists")
	}
	if result.Error != nil {
		return "", result.Error
	}
	return record.ID, nil
}

func (m *TransferDaoImpl) filteredQuery(ctx context.Context, filter model.TransferFilter, opts ...db.Option) *gorm.DB {
	tx := m.baseQuery(ctx, opts...)
	if len(filter.IDs) > 0 {
		tx = tx.Where("id in ?", filter.IDs)
	}
	if filter.TaskId != "" {
		tx = tx.Where("task_id = ?", filter.TaskId)
	}
	if filter.BeforeID != "" {
		tx = tx.Where("id < ?", filter.BeforeID)
	}
	return tx
}

func (m *TransferDaoImpl) List(ctx context.Context, filter model.TransferFilter, afterID model.TransferID, limit int, opts ...db.Option) ([]*pmodel.Transfer, error) {
	var records []*pmodel.Transfer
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

func (m *TransferDaoImpl) Count(ctx context.Context, filter model.TransferFilter, opts ...db.Option) (int64, error) {
	tx := m.filteredQuery(ctx, filter, opts...)
	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (m *TransferDaoImpl) Update(ctx context.Context, id model.TransferID, fields map[string]interface{}, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Updates(fields)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return core.NewAlreadyExistsError("transfer already exists")
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("transfer %s not found", id)
	}
	return nil
}

func (m *TransferDaoImpl) Delete(ctx context.Context, id model.TransferID, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Delete(&pmodel.Transfer{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("transfer %s not found", id)
	}
	return nil
}
