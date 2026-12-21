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

var _ domainrepo.ITaskRepo = (*MemoryTaskRepo)(nil)

type MemoryTaskRepo struct {
	mu             sync.RWMutex
	items          map[model.TaskID]model.TaskSnapshot
	pageTokenCodec *pagination.CursorCodec
}

func NewMemoryTaskRepo(codec *pagination.CursorCodec) domainrepo.ITaskRepo {
	return &MemoryTaskRepo{
		items:          make(map[model.TaskID]model.TaskSnapshot),
		pageTokenCodec: codec,
	}
}

func (r *MemoryTaskRepo) GetTask(ctx context.Context, id model.TaskID) (*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot, ok := r.items[id]
	if !ok {
		return nil, core.NewNotFoundError("task %s not found", id)
	}

	return model.RebuildTask(snapshot), nil
}

func (r *MemoryTaskRepo) ListTasks(ctx context.Context, query model.ListTaskQuery) (model.ListTaskResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var ids map[model.TaskID]struct{}
	if len(query.Filter.IDs) > 0 {
		ids = make(map[model.TaskID]struct{}, len(query.Filter.IDs))
		for _, id := range query.Filter.IDs {
			ids[id] = struct{}{}
		}
	}

	snapshots := make([]model.TaskSnapshot, 0, len(r.items))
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

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "task", query.Filter)
	if err != nil {
		return model.ListTaskResult{}, core.NewBadRequestError("resolve task pagination: %v", err)
	}

	start := 0
	if afterID != "" {
		start = sort.Search(len(snapshots), func(i int) bool {
			return snapshots[i].ID < model.TaskID(afterID)
		})
	}
	if start >= len(snapshots) {
		return model.ListTaskResult{TotalCount: totalCount}, nil
	}

	end := start + pageSize
	if end > len(snapshots) {
		end = len(snapshots)
	}
	nextPageToken := ""
	if end < len(snapshots) {
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(snapshots[end-1].ID), binding)
		if err != nil {
			return model.ListTaskResult{}, err
		}
	}
	items := make([]*model.Task, 0, end-start)
	for _, snapshot := range snapshots[start:end] {
		items = append(items, model.RebuildTask(snapshot))
	}

	return model.ListTaskResult{
		Items:         items,
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *MemoryTaskRepo) CreateTask(ctx context.Context, entity *model.Task) (*model.Task, error) {
	if entity == nil {
		return nil, fmt.Errorf("task is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return nil, fmt.Errorf("task id is empty")
	}
	if _, exists := r.items[snapshot.ID]; exists {
		return nil, core.NewAlreadyExistsError("task %s already exists", snapshot.ID)
	}
	if err := r.checkUniqueIndexes(snapshot); err != nil {
		return nil, err
	}

	r.items[snapshot.ID] = snapshot

	return model.RebuildTask(snapshot), nil
}

func (r *MemoryTaskRepo) UpdateTask(ctx context.Context, entity *model.Task, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("task is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return fmt.Errorf("task id is empty")
	}

	stored, ok := r.items[snapshot.ID]
	if !ok {
		return core.NewNotFoundError("task %s not found", snapshot.ID)
	}

	updated := model.RebuildTask(stored)
	if err := updated.ApplyUpdate(model.UpdateTaskInput{
		UpdateMask:     updateMask,
		Name:           snapshot.Name,
		SourceId:       snapshot.SourceId,
		SourcePath:     snapshot.SourcePath,
		TargetSourceId: snapshot.TargetSourceId,
		TargetPath:     snapshot.TargetPath,
		CreateTime:     snapshot.CreateTime,
		UpdateTime:     snapshot.UpdateTime,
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

func (r *MemoryTaskRepo) DeleteTask(ctx context.Context, id model.TaskID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return core.NewNotFoundError("task %s not found", id)
	}
	delete(r.items, id)

	return nil
}

// checkUniqueIndexes is called with the write lock held. Soft-deleted records
// still occupy their unique keys.
func (r *MemoryTaskRepo) checkUniqueIndexes(snapshot model.TaskSnapshot) error {
	for id, stored := range r.items {
		if id == snapshot.ID {
			continue
		}
		if reflect.DeepEqual(stored.Name, snapshot.Name) {
			return core.NewAlreadyExistsError("task already exists")
		}
	}
	return nil
}
