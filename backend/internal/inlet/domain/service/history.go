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
		limit = 20
	}

	if limit < 1 || limit > 200 {
		return nil, model.ErrInvalid
	}

	page, err := w.transfers.ListTransfers(ctx, model.ListTransferQuery{
		Filter: model.TransferFilter{
			TaskId:   task,
			BeforeID: model.TransferID(before),
		},
		PageSize:       limit,
		SkipTotalCount: true,
	})
	if err != nil {
		return nil, err
	}

	var all []*model.Transfer
	if task == "" && before == "" {
		all, err = w.listAllTransfers(ctx)
		if err != nil {
			return nil, err
		}
	}

	w.mu.Lock()
	defer w.mu.Unlock()

	out := &model.TransferList{
		Transfers: make([]*model.Transfer, 0, len(page.Items)),
	}
	activeByID := make(map[model.TransferID]*model.Transfer, len(w.running))
	for _, active := range w.running {
		if active.snap == nil {
			continue
		}
		snap := *active.snap
		if active.bytes != nil {
			snap.FileBytes = active.bytes.Load()
			if snap.Phase != "verify_local" {
				snap.Bytes += snap.FileBytes
			}
		}
		t := model.RebuildTransfer(snap)
		activeByID[t.ID()] = t
		if out.Running == nil || t.UpdatedMs() >= out.Running.UpdatedMs() {
			out.Running = t
		}
	}

	for _, j := range page.Items {
		if running, ok := activeByID[j.ID()]; ok {
			out.Transfers = append(out.Transfers, running)
			continue
		}
		out.Transfers = append(out.Transfers, j)
	}
	if page.NextPageToken != "" && len(page.Items) > 0 {
		out.NextBefore = string(page.Items[len(page.Items)-1].ID())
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
