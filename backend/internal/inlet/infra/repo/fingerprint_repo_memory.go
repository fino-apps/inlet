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

var _ domainrepo.IFingerprintRepo = (*MemoryFingerprintRepo)(nil)

type MemoryFingerprintRepo struct {
	mu             sync.RWMutex
	items          map[model.FingerprintID]model.FingerprintSnapshot
	pageTokenCodec *pagination.CursorCodec
}

func NewMemoryFingerprintRepo(codec *pagination.CursorCodec) domainrepo.IFingerprintRepo {
	return &MemoryFingerprintRepo{
		items:          make(map[model.FingerprintID]model.FingerprintSnapshot),
		pageTokenCodec: codec,
	}
}

func (r *MemoryFingerprintRepo) GetFingerprint(ctx context.Context, id model.FingerprintID) (*model.Fingerprint, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	snapshot, ok := r.items[id]
	if !ok {
		return nil, core.NewNotFoundError("fingerprint %s not found", id)
	}

	return model.RebuildFingerprint(snapshot), nil
}

func (r *MemoryFingerprintRepo) ListFingerprints(ctx context.Context, query model.ListFingerprintQuery) (model.ListFingerprintResult, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	var ids map[model.FingerprintID]struct{}
	if len(query.Filter.IDs) > 0 {
		ids = make(map[model.FingerprintID]struct{}, len(query.Filter.IDs))
		for _, id := range query.Filter.IDs {
			ids[id] = struct{}{}
		}
	}

	snapshots := make([]model.FingerprintSnapshot, 0, len(r.items))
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

	afterID, pageSize, binding, err := pagination.ResolveKeyset(r.pageTokenCodec, query.PageToken, query.PageSize, "fingerprint", query.Filter)
	if err != nil {
		return model.ListFingerprintResult{}, core.NewBadRequestError("resolve fingerprint pagination: %v", err)
	}

	start := 0
	if afterID != "" {
		start = sort.Search(len(snapshots), func(i int) bool {
			return snapshots[i].ID < model.FingerprintID(afterID)
		})
	}
	if start >= len(snapshots) {
		return model.ListFingerprintResult{TotalCount: totalCount}, nil
	}

	end := start + pageSize
	if end > len(snapshots) {
		end = len(snapshots)
	}
	nextPageToken := ""
	if end < len(snapshots) {
		nextPageToken, err = r.pageTokenCodec.EncodeKeyset(string(snapshots[end-1].ID), binding)
		if err != nil {
			return model.ListFingerprintResult{}, err
		}
	}
	items := make([]*model.Fingerprint, 0, end-start)
	for _, snapshot := range snapshots[start:end] {
		items = append(items, model.RebuildFingerprint(snapshot))
	}

	return model.ListFingerprintResult{
		Items:         items,
		TotalCount:    totalCount,
		NextPageToken: nextPageToken,
	}, nil
}

func (r *MemoryFingerprintRepo) CreateFingerprint(ctx context.Context, entity *model.Fingerprint) (*model.Fingerprint, error) {
	if entity == nil {
		return nil, fmt.Errorf("fingerprint is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return nil, fmt.Errorf("fingerprint id is empty")
	}
	if _, exists := r.items[snapshot.ID]; exists {
		return nil, core.NewAlreadyExistsError("fingerprint %s already exists", snapshot.ID)
	}

	r.items[snapshot.ID] = snapshot

	return model.RebuildFingerprint(snapshot), nil
}

func (r *MemoryFingerprintRepo) UpdateFingerprint(ctx context.Context, entity *model.Fingerprint, updateMask []string) error {
	if entity == nil {
		return fmt.Errorf("fingerprint is nil")
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	snapshot := entity.Snapshot()
	if snapshot.ID == "" {
		return fmt.Errorf("fingerprint id is empty")
	}

	stored, ok := r.items[snapshot.ID]
	if !ok {
		return core.NewNotFoundError("fingerprint %s not found", snapshot.ID)
	}

	updated := model.RebuildFingerprint(stored)
	if err := updated.ApplyUpdate(model.UpdateFingerprintInput{
		UpdateMask:  updateMask,
		VersionHash: snapshot.VersionHash,
		DigestHash:  snapshot.DigestHash,
		CreateTime:  snapshot.CreateTime,
		UpdateTime:  snapshot.UpdateTime,
	}); err != nil {
		return err
	}
	r.items[snapshot.ID] = updated.Snapshot()

	return nil
}

func (r *MemoryFingerprintRepo) DeleteFingerprint(ctx context.Context, id model.FingerprintID) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.items[id]; !ok {
		return core.NewNotFoundError("fingerprint %s not found", id)
	}
	delete(r.items, id)

	return nil
}
