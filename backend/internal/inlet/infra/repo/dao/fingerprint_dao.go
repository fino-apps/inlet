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

//go:generate mockgen -destination=mocks/fingerprint_dao.go -package=mocks . IFingerprintDao
type IFingerprintDao interface {
	Get(ctx context.Context, id model.FingerprintID, opts ...db.Option) (*pmodel.Fingerprint, error)
	List(ctx context.Context, filter model.FingerprintFilter, afterID model.FingerprintID, limit int, opts ...db.Option) ([]*pmodel.Fingerprint, error)
	Count(ctx context.Context, filter model.FingerprintFilter, opts ...db.Option) (int64, error)
	Create(ctx context.Context, record *pmodel.Fingerprint, opts ...db.Option) (model.FingerprintID, error)
	Update(ctx context.Context, id model.FingerprintID, fields map[string]interface{}, opts ...db.Option) error
	Delete(ctx context.Context, id model.FingerprintID, opts ...db.Option) error
}

type FingerprintDaoImpl struct {
	p db.Provider
}

func NewFingerprintDaoImpl(p db.Provider) IFingerprintDao {
	return &FingerprintDaoImpl{
		p: p,
	}
}

func AutoMigrateFingerprint(provider db.Provider) error {
	if provider == nil {
		return fmt.Errorf("db provider is nil")
	}

	gdb := provider.NewSession(context.Background())
	if gdb == nil {
		return fmt.Errorf("gorm DB is nil")
	}

	if err := gdb.AutoMigrate(&pmodel.Fingerprint{}); err != nil {
		return fmt.Errorf("auto migrate fingerprint model: %w", err)
	}

	return nil
}

func (m *FingerprintDaoImpl) baseQuery(ctx context.Context, opts ...db.Option) *gorm.DB {
	tx := m.p.NewSession(ctx, opts...).Model(&pmodel.Fingerprint{})
	return tx
}

func (m *FingerprintDaoImpl) Get(ctx context.Context, id model.FingerprintID, opts ...db.Option) (*pmodel.Fingerprint, error) {
	record := &pmodel.Fingerprint{}
	err := m.baseQuery(ctx, opts...).First(record, "id = ?", id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, core.NewNotFoundError("fingerprint %s not found", id)
	}
	if err != nil {
		return nil, err
	}
	return record, nil
}

func (m *FingerprintDaoImpl) Create(ctx context.Context, record *pmodel.Fingerprint, opts ...db.Option) (model.FingerprintID, error) {
	result := m.p.NewSession(ctx, opts...).Create(record)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return "", core.NewAlreadyExistsError("fingerprint already exists")
	}
	if result.Error != nil {
		return "", result.Error
	}
	return record.ID, nil
}

func (m *FingerprintDaoImpl) filteredQuery(ctx context.Context, filter model.FingerprintFilter, opts ...db.Option) *gorm.DB {
	tx := m.baseQuery(ctx, opts...)
	if len(filter.IDs) > 0 {
		tx = tx.Where("id in ?", filter.IDs)
	}
	return tx
}

func (m *FingerprintDaoImpl) List(ctx context.Context, filter model.FingerprintFilter, afterID model.FingerprintID, limit int, opts ...db.Option) ([]*pmodel.Fingerprint, error) {
	var records []*pmodel.Fingerprint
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

func (m *FingerprintDaoImpl) Count(ctx context.Context, filter model.FingerprintFilter, opts ...db.Option) (int64, error) {
	tx := m.filteredQuery(ctx, filter, opts...)
	var count int64
	if err := tx.Count(&count).Error; err != nil {
		return 0, err
	}
	return count, nil
}

func (m *FingerprintDaoImpl) Update(ctx context.Context, id model.FingerprintID, fields map[string]interface{}, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Updates(fields)
	if errors.Is(result.Error, gorm.ErrDuplicatedKey) {
		return core.NewAlreadyExistsError("fingerprint already exists")
	}
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("fingerprint %s not found", id)
	}
	return nil
}

func (m *FingerprintDaoImpl) Delete(ctx context.Context, id model.FingerprintID, opts ...db.Option) error {
	result := m.baseQuery(ctx, opts...).Where("id = ?", id).Delete(&pmodel.Fingerprint{})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return core.NewNotFoundError("fingerprint %s not found", id)
	}
	return nil
}
