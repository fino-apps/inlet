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

var _ domainrepo.ITransferRepo = (*TransferRepoImpl)(nil)

type TransferRepoDeps struct {
	TransferDao    dao.ITransferDao
	PageTokenCodec *pagination.CursorCodec
}

type TransferRepoImpl struct {
	transferDao    dao.ITransferDao
	pageTokenCodec *pagination.CursorCodec
}

func NewTransferRepo(deps TransferRepoDeps) domainrepo.ITransferRepo {
	return &TransferRepoImpl{
		transferDao:    deps.TransferDao,
		pageTokenCodec: deps.PageTokenCodec,
	}
}

func (r *TransferRepoImpl) GetTransfer(ctx context.Context, id model.TransferID) (*model.Transfer, error) {
	if r.transferDao == nil {
		return nil, fmt.Errorf("transfer dao is nil")
	}

	record, err := r.transferDao.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get transfer %s: %w", id, err)
	}

	return repomapper.RecordToTransfer(record), nil
}

func (r *TransferRepoImpl) ListTransfers(ctx context.Context, query model.ListTransferQuery) (model.ListTransferResult, error) {
	if r.transferDao == nil {
		return model.ListTransferResult{}, fmt.Errorf("transfer dao is nil")
	}

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "transfer", query.Filter)
	if err != nil {
		return model.ListTransferResult{}, core.NewBadRequestError("resolve transfer pagination: %v", err)
	}

	records, err := r.transferDao.List(ctx, query.Filter, model.TransferID(afterID), pageSize+1)
	if err != nil {
		return model.ListTransferResult{}, fmt.Errorf("list transfers: %w", err)
	}

	var totalCount int32
	if !query.SkipTotalCount {
		total, countErr := r.transferDao.Count(ctx, query.Filter)
		if countErr != nil {
			return model.ListTransferResult{}, fmt.Errorf("count transfers: %w", countErr)
		}
		totalCount = clampInt32(total)
	}

	nextPageToken := ""
	if len(records) > pageSize {
		records = records[:pageSize]
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(records[len(records)-1].ID), binding)
		if err != nil {
			return model.ListTransferResult{}, fmt.Errorf("failed to encode page token: %w", err)
		}
	}

	return model.ListTransferResult{
		Items:         repomapper.RecordsToTransfers(records),
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *TransferRepoImpl) CreateTransfer(ctx context.Context, entity *model.Transfer) (*model.Transfer, error) {
	if entity == nil {
		return nil, fmt.Errorf("transfer is nil")
	}

	if r.transferDao == nil {
		return nil, fmt.Errorf("transfer dao is nil")
	}

	record := repomapper.TransferToRecord(entity)
	if _, err := r.transferDao.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("create transfer: %w", err)
	}

	return repomapper.RecordToTransfer(record), nil
}

func (r *TransferRepoImpl) UpdateTransfer(ctx context.Context, entity *model.Transfer, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("transfer is nil")
	}

	if r.transferDao == nil {
		return fmt.Errorf("transfer dao is nil")
	}

	snapshot := entity.Snapshot()
	if err := r.transferDao.Update(ctx, snapshot.ID, repomapper.TransferFields(snapshot, updateMask)); err != nil {
		return fmt.Errorf("update transfer %s: %w", snapshot.ID, err)
	}

	return nil
}

func (r *TransferRepoImpl) DeleteTransfer(ctx context.Context, id model.TransferID) error {
	if r.transferDao == nil {
		return fmt.Errorf("transfer dao is nil")
	}

	if err := r.transferDao.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete transfer %s: %w", id, err)
	}

	return nil
}
