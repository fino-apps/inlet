package repo

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"sync"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	domainrepo "github.com/fino-apps/inlet/backend/internal/inlet/domain/repo"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/pagination"
)

var _ domainrepo.ISourceRepo = (*MemorySourceRepo)(nil)

type MemorySourceRepo struct {
	mu             sync.RWMutex
	items          map[model.SourceID]model.SourceSnapshot
	pageTokenCodec *pagination.CursorCodec
}

func NewMemorySourceRepo(codec *pagination.CursorCodec) domainrepo.ISourceRepo {
	return &MemorySourceRepo{
		items:          make(map[model.SourceID]model.SourceSnapshot),
		pageTokenCodec: codec,
	}
}

func (r *MemorySourceRepo) GetSource(ctx context.Context, id model.SourceID) (*model.Source, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot, ok := r.items[id]
	if !ok {
		return nil, core.NewNotFoundError("source %s not found", id)
	}

	return model.RebuildSource(snapshot), nil
}

func (r *MemorySourceRepo) ListSources(ctx context.Context, query model.ListSourceQuery) (model.ListSourceResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var ids map[model.SourceID]struct{}
	if len(query.Filter.IDs) > 0 {
		ids = make(map[model.SourceID]struct{}, len(query.Filter.IDs))
		for _, id := range query.Filter.IDs {
			ids[id] = struct{}{}
		}
	}

	snapshots := make([]model.SourceSnapshot, 0, len(r.items))
	for id, snapshot := range r.items {
		if ids != nil {
			if _, ok := ids[id]; !ok {
				continue
			}
		}
		snapshots = append(snapshots, snapshot)
	}

	sort.Slice(snapshots, func(i, j int) bool {
		return snapshots[i].ID > snapshots[j].ID
	})

	var totalCount int32
	if !query.SkipTotalCount {
		totalCount = clampInt32(int64(len(snapshots)))
	}

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "source", query.Filter)
	if err != nil {
		return model.ListSourceResult{}, core.NewBadRequestError("resolve source pagination: %v", err)
	}

	start := 0
	if afterID != "" {
		start = sort.Search(len(snapshots), func(i int) bool {
			return snapshots[i].ID < model.SourceID(afterID)
		})
	}
	if start >= len(snapshots) {
		return model.ListSourceResult{TotalCount: totalCount}, nil
	}

	end := start + pageSize
	if end > len(snapshots) {
		end = len(snapshots)
	}
	nextPageToken := ""
	if end < len(snapshots) {
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(snapshots[end-1].ID), binding)
		if err != nil {
			return model.ListSourceResult{}, err
		}
	}
	items := make([]*model.Source, 0, end-start)
	for _, snapshot := range snapshots[start:end] {
		items = append(items, model.RebuildSource(snapshot))
	}

	return model.ListSourceResult{
		Items:         items,
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *MemorySourceRepo) CreateSource(ctx context.Context, entity *model.Source) (*model.Source, error) {
	if entity == nil {
		return nil, fmt.Errorf("source is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return nil, fmt.Errorf("source id is empty")
	}
	if _, exists := r.items[snapshot.ID]; exists {
		return nil, core.NewAlreadyExistsError("source %s already exists", snapshot.ID)
	}
	if err := r.checkUniqueIndexes(snapshot); err != nil {
		return nil, err
	}

	r.items[snapshot.ID] = snapshot

	return model.RebuildSource(snapshot), nil
}

func (r *MemorySourceRepo) UpdateSource(ctx context.Context, entity *model.Source, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("source is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return fmt.Errorf("source id is empty")
	}

	stored, ok := r.items[snapshot.ID]
	if !ok {
		return core.NewNotFoundError("source %s not found", snapshot.ID)
	}

	updated := model.RebuildSource(stored)
	if err := updated.ApplyUpdate(model.UpdateSourceInput{
		UpdateMask:   updateMask,
		Name:         snapshot.Name,
		Path:         snapshot.Path,
		Url:          snapshot.Url,
		Username:     snapshot.Username,
		SealedSecret: snapshot.SealedSecret,
		CreateTime:   snapshot.CreateTime,
		UpdateTime:   snapshot.UpdateTime,
	}); err != nil {
		return err
	}
	snapshot = updated.Snapshot()
	if err := r.checkUniqueIndexes(snapshot); err != nil {
		return err
	}
	r.items[snapshot.ID] = snapshot

	return nil
}

func (r *MemorySourceRepo) DeleteSource(ctx context.Context, id model.SourceID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return core.NewNotFoundError("source %s not found", id)
	}
	delete(r.items, id)

	return nil
}

// checkUniqueIndexes is called with the write lock held. Soft-deleted records
// still occupy their unique keys.
func (r *MemorySourceRepo) checkUniqueIndexes(snapshot model.SourceSnapshot) error {
	for id, stored := range r.items {
		if id == snapshot.ID {
			continue
		}
		if reflect.DeepEqual(stored.Name, snapshot.Name) {
			return core.NewAlreadyExistsError("source already exists")
		}
	}
	return nil
}
