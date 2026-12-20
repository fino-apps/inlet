package service

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

func (w *Workspace) Clear(ctx context.Context, id string, finished bool) error {
	if finished && id == "" {
		return w.pruneFinished(ctx, true)
	}

	if finished || id == "" {
		return model.ErrInvalid
	}

	job, err := w.transfers.GetTransfer(ctx, model.TransferID(id))
	if err != nil {
		return mapRepoError(err)
	}

	if job.IsActive() {
		return model.ErrBusy
	}

	return mapRepoError(w.transfers.DeleteTransfer(ctx, job.ID()))
}

func (w *Workspace) Transfers(ctx context.Context, before, task string, limit int) (*model.TransferList, error) {
	if limit == 0 {
		limit = 50
	}

	if limit < 1 || limit > 200 {
		return nil, model.ErrInvalid
	}

	all, err := w.listAllTransfers(ctx)
	if err != nil {
		return nil, err
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	out := &model.TransferList{}
	if w.current != nil {
		snap := *w.current
		if w.bytes != nil {
			snap.FileBytes = w.bytes.Load()
			if snap.Phase != "verify_local" {
				snap.Bytes += snap.FileBytes
			}
		}
		out.Running = model.RebuildTransfer(snap)
	}

	var filtered []*model.Transfer
	for _, j := range all {
		if task != "" && j.TaskId() != task {
			continue
		}
		if before != "" && string(j.ID()) >= before {
			continue
		}
		if out.Running != nil && j.ID() == out.Running.ID() {
			filtered = append(filtered, out.Running)
			continue
		}
		filtered = append(filtered, j)
	}

	if len(filtered) > limit {
		out.Transfers = filtered[:limit]
		out.NextBefore = string(filtered[limit-1].ID())
	} else {
		out.Transfers = filtered
	}

	if task != "" || before != "" {
		return out, nil
	}

	latestByTask := make(map[string]*model.Transfer)
	var latestFinished *model.Transfer
	for _, j := range all {
		if j.IsActive() {
			out.ActiveCount++
		} else if latestFinished == nil || j.UpdatedMs() > latestFinished.UpdatedMs() {
			latestFinished = j
		}

		if j.TaskId() != "" {
			if _, ok := latestByTask[j.TaskId()]; !ok {
				latestByTask[j.TaskId()] = j
				out.LatestTasks = append(out.LatestTasks, j)
			}
		}
	}

	if latestFinished != nil {
		out.CompletionID = string(latestFinished.ID())
		out.CompletionStatus = latestFinished.Status()
	}

	return out, nil
}
