package repo

import (
	"context"
	"fmt"
	"sort"
	"sync"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	domainrepo "github.com/fino-apps/inlet/backend/internal/inlet/domain/repo"
	"github.com/fino-io/core/go/fino/core"
	"github.com/fino-io/finokit/pagination"
)

var _ domainrepo.ITransferRepo = (*MemoryTransferRepo)(nil)

type MemoryTransferRepo struct {
	mu             sync.RWMutex
	items          map[model.TransferID]model.TransferSnapshot
	pageTokenCodec *pagination.CursorCodec
}

func NewMemoryTransferRepo(codec *pagination.CursorCodec) domainrepo.ITransferRepo {
	return &MemoryTransferRepo{
		items:          make(map[model.TransferID]model.TransferSnapshot),
		pageTokenCodec: codec,
	}
}

func (r *MemoryTransferRepo) GetTransfer(ctx context.Context, id model.TransferID) (*model.Transfer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot, ok := r.items[id]
	if !ok {
		return nil, core.NewNotFoundError("transfer %s not found", id)
	}

	return model.RebuildTransfer(snapshot), nil
}

func (r *MemoryTransferRepo) ListTransfers(ctx context.Context, query model.ListTransferQuery) (model.ListTransferResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var ids map[model.TransferID]struct{}
	if len(query.Filter.IDs) > 0 {
		ids = make(map[model.TransferID]struct{}, len(query.Filter.IDs))
		for _, id := range query.Filter.IDs {
			ids[id] = struct{}{}
		}
	}

	snapshots := make([]model.TransferSnapshot, 0, len(r.items))
	for id, snapshot := range r.items {
		if ids != nil {
			if _, ok := ids[id]; !ok {
				continue
			}
		}
		if query.Filter.TaskId != "" && snapshot.TaskId != query.Filter.TaskId {
			continue
		}
		if query.Filter.BeforeID != "" && snapshot.ID >= query.Filter.BeforeID {
			continue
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

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "transfer", query.Filter)
	if err != nil {
		return model.ListTransferResult{}, core.NewBadRequestError("resolve transfer pagination: %v", err)
	}

	start := 0
	if afterID != "" {
		start = sort.Search(len(snapshots), func(i int) bool {
			return snapshots[i].ID < model.TransferID(afterID)
		})
	}
	if start >= len(snapshots) {
		return model.ListTransferResult{TotalCount: totalCount}, nil
	}

	end := start + pageSize
	if end > len(snapshots) {
		end = len(snapshots)
	}
	nextPageToken := ""
	if end < len(snapshots) {
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(snapshots[end-1].ID), binding)
		if err != nil {
			return model.ListTransferResult{}, err
		}
	}
	items := make([]*model.Transfer, 0, end-start)
	for _, snapshot := range snapshots[start:end] {
		items = append(items, model.RebuildTransfer(snapshot))
	}

	return model.ListTransferResult{
		Items:         items,
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *MemoryTransferRepo) CreateTransfer(ctx context.Context, entity *model.Transfer) (*model.Transfer, error) {
	if entity == nil {
		return nil, fmt.Errorf("transfer is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return nil, fmt.Errorf("transfer id is empty")
	}
	if _, exists := r.items[snapshot.ID]; exists {
		return nil, core.NewAlreadyExistsError("transfer %s already exists", snapshot.ID)
	}

	r.items[snapshot.ID] = snapshot

	return model.RebuildTransfer(snapshot), nil
}

func (r *MemoryTransferRepo) UpdateTransfer(ctx context.Context, entity *model.Transfer, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("transfer is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return fmt.Errorf("transfer id is empty")
	}

	stored, ok := r.items[snapshot.ID]
	if !ok {
		return core.NewNotFoundError("transfer %s not found", snapshot.ID)
	}

	updated := model.RebuildTransfer(stored)
	if err := updated.ApplyUpdate(model.UpdateTransferInput{
		UpdateMask:     updateMask,
		TaskId:         snapshot.TaskId,
		SourceId:       snapshot.SourceId,
		SourcePath:     snapshot.SourcePath,
		TargetSourceId: snapshot.TargetSourceId,
		TargetPath:     snapshot.TargetPath,
		Status:         snapshot.Status,
		UpdatedMs:      snapshot.UpdatedMs,
		Bytes:          snapshot.Bytes,
		Total:          snapshot.Total,
		Copied:         snapshot.Copied,
		Skipped:        snapshot.Skipped,
		Conflicts:      snapshot.Conflicts,
		Failed:         snapshot.Failed,
		DetailsJson:    snapshot.DetailsJson,
		Current:        snapshot.Current,
		SourceName:     snapshot.SourceName,
		TargetName:     snapshot.TargetName,
		Policy:         snapshot.Policy,
		RetryOf:        snapshot.RetryOf,
		Phase:          snapshot.Phase,
		FileSize:       snapshot.FileSize,
		FileBytes:      snapshot.FileBytes,
		CreateTime:     snapshot.CreateTime,
		UpdateTime:     snapshot.UpdateTime,
	}); err != nil {
		return err
	}
	r.items[snapshot.ID] = updated.Snapshot()

	return nil
}

func (r *MemoryTransferRepo) DeleteTransfer(ctx context.Context, id model.TransferID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return core.NewNotFoundError("transfer %s not found", id)
	}
	delete(r.items, id)

	return nil
}
