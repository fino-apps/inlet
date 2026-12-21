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

var _ domainrepo.ISourceRepo = (*SourceRepoImpl)(nil)

type SourceRepoDeps struct {
	SourceDao      dao.ISourceDao
	PageTokenCodec *pagination.CursorCodec
}

type SourceRepoImpl struct {
	sourceDao      dao.ISourceDao
	pageTokenCodec *pagination.CursorCodec
}

func NewSourceRepo(deps SourceRepoDeps) domainrepo.ISourceRepo {
	return &SourceRepoImpl{
		sourceDao:      deps.SourceDao,
		pageTokenCodec: deps.PageTokenCodec,
	}
}

func (r *SourceRepoImpl) GetSource(ctx context.Context, id model.SourceID) (*model.Source, error) {
	if r.sourceDao == nil {
		return nil, fmt.Errorf("source dao is nil")
	}

	record, err := r.sourceDao.Get(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("get source %s: %w", id, err)
	}

	return repomapper.RecordToSource(record), nil
}

func (r *SourceRepoImpl) ListSources(ctx context.Context, query model.ListSourceQuery) (model.ListSourceResult, error) {
	if r.sourceDao == nil {
		return model.ListSourceResult{}, fmt.Errorf("source dao is nil")
	}

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "source", query.Filter)
	if err != nil {
		return model.ListSourceResult{}, core.NewBadRequestError("resolve source pagination: %v", err)
	}

	records, err := r.sourceDao.List(ctx, query.Filter, model.SourceID(afterID), pageSize+1)
	if err != nil {
		return model.ListSourceResult{}, fmt.Errorf("list sources: %w", err)
	}

	var totalCount int32
	if !query.SkipTotalCount {
		total, countErr := r.sourceDao.Count(ctx, query.Filter)
		if countErr != nil {
			return model.ListSourceResult{}, fmt.Errorf("count sources: %w", countErr)
		}
		totalCount = clampInt32(total)
	}

	nextPageToken := ""
	if len(records) > pageSize {
		records = records[:pageSize]
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(records[len(records)-1].ID), binding)
		if err != nil {
			return model.ListSourceResult{}, fmt.Errorf("failed to encode page token: %w", err)
		}
	}

	return model.ListSourceResult{
		Items:         repomapper.RecordsToSources(records),
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *SourceRepoImpl) CreateSource(ctx context.Context, entity *model.Source) (*model.Source, error) {
	if entity == nil {
		return nil, fmt.Errorf("source is nil")
	}

	if r.sourceDao == nil {
		return nil, fmt.Errorf("source dao is nil")
	}

	record := repomapper.SourceToRecord(entity)
	if _, err := r.sourceDao.Create(ctx, record); err != nil {
		return nil, fmt.Errorf("create source: %w", err)
	}

	return repomapper.RecordToSource(record), nil
}

func (r *SourceRepoImpl) UpdateSource(ctx context.Context, entity *model.Source, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("source is nil")
	}

	if r.sourceDao == nil {
		return fmt.Errorf("source dao is nil")
	}

	snapshot := entity.Snapshot()
	if err := r.sourceDao.Update(ctx, snapshot.ID, repomapper.SourceFields(snapshot, updateMask)); err != nil {
		return fmt.Errorf("update source %s: %w", snapshot.ID, err)
	}

	return nil
}

func (r *SourceRepoImpl) DeleteSource(ctx context.Context, id model.SourceID) error {
	if r.sourceDao == nil {
		return fmt.Errorf("source dao is nil")
	}

	if err := r.sourceDao.Delete(ctx, id); err != nil {
		return fmt.Errorf("delete source %s: %w", id, err)
	}

	return nil
}
