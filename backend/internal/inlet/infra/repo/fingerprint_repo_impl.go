package repo

import (
	"context"
	"fmt"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	domainrepo "github.com/fino-apps/inlet/backend/internal/inlet/domain/repo"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/dao"
	repomapper "github.com/fino-apps/inlet/backend/internal/inlet/infra/repo/mapper"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/pagination"
)

var _ domainrepo.IFingerprintRepo = (*FingerprintRepoImpl)(nil)

type FingerprintRepoDeps struct {
	FingerprintDao dao.IFingerprintDao
	PageTokenCodec *pagination.CursorCodec
}

type FingerprintRepoImpl struct {
	fingerprintDao dao.IFingerprintDao
	pageTokenCodec *pagination.CursorCodec
}

func NewFingerprintRepo(deps FingerprintRepoDeps) domainrepo.IFingerprintRepo {
	return &FingerprintRepoImpl{
		fingerprintDao: deps.FingerprintDao,
		pageTokenCodec: deps.PageTokenCodec,
	}
}

func (r *FingerprintRepoImpl) GetFingerprint(ctx context.Context, id model.FingerprintID) (*model.Fingerprint, error) {
	if r.fingerprintDao == nil {
		return nil, fmt.Errorf("fingerprint dao is nil")
	}

	record, err := r.fingerprintDao.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get fingerprint %s: %w", id, err)
	}

	return repomapper.RecordToFingerprint(record), nil
}

func (r *FingerprintRepoImpl) ListFingerprints(ctx context.Context, query model.ListFingerprintQuery) (model.ListFingerprintResult, error) {
	if r.fingerprintDao == nil {
		return model.ListFingerprintResult{}, fmt.Errorf("fingerprint dao is nil")
	}

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "fingerprint", query.Filter)
	if err != nil {
		return model.ListFingerprintResult{}, core.NewBadRequestError("resolve fingerprint pagination: %v", err)
	}

	records, err := r.fingerprintDao.List(ctx, query.Filter, model.FingerprintID(afterID), pageSize+1)
	if err != nil {
		return model.ListFingerprintResult{}, fmt.Errorf("list fingerprints: %w", err)
	}

	var totalCount int32
	if !query.SkipTotalCount {
		total, countErr := r.fingerprintDao.Count(ctx, query.Filter)
		if countErr != nil {
			return model.ListFingerprintResult{}, fmt.Errorf("count fingerprints: %w", countErr)
		}
		totalCount = clampInt32(total)
	}

	nextPageToken := ""
	if len(records) > pageSize {
		records = records[:pageSize]
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(records[len(records)-1].ID), binding)
		if err != nil {
			return model.ListFingerprintResult{}, fmt.Errorf("failed to encode page token: %w", err)
		}
	}

	return model.ListFingerprintResult{
		Items:         repomapper.RecordsToFingerprints(records),
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *FingerprintRepoImpl) CreateFingerprint(ctx context.Context, entity *model.Fingerprint) (*model.Fingerprint, error) {
	if entity == nil {
		return nil, fmt.Errorf("fingerprint is nil")
	}

	if r.fingerprintDao == nil {
		return nil, fmt.Errorf("fingerprint dao is nil")
	}

	record := repomapper.FingerprintToRecord(entity)
	if _, err := r.fingerprintDao.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("create fingerprint: %w", err)
	}

	return repomapper.RecordToFingerprint(record), nil
}

func (r *FingerprintRepoImpl) UpdateFingerprint(ctx context.Context, entity *model.Fingerprint, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("fingerprint is nil")
	}

	if r.fingerprintDao == nil {
		return fmt.Errorf("fingerprint dao is nil")
	}

	snapshot := entity.Snapshot()
	if err := r.fingerprintDao.Update(ctx, snapshot.ID, repomapper.FingerprintFields(snapshot, updateMask)); err != nil {
		return fmt.Errorf("update fingerprint %s: %w", snapshot.ID, err)
	}

	return nil
}

func (r *FingerprintRepoImpl) DeleteFingerprint(ctx context.Context, id model.FingerprintID) error {
	if r.fingerprintDao == nil {
		return fmt.Errorf("fingerprint dao is nil")
	}

	if err := r.fingerprintDao.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete fingerprint %s: %w", id, err)
	}

	return nil
}
