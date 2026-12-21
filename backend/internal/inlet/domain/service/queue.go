package service

import (
	"context"
	"path"
	"slices"
	"strings"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
)

func (w *Workspace) Enqueue(ctx context.Context, taskID string, sources []model.Location, to model.Location) error {
	if taskID != "" {
		task, err := w.tasks.GetTask(ctx, model.TaskID(taskID))
		if err != nil {
			return mapRepoError(err)
		}

		if err := w.taskIdle(ctx, taskID); err != nil {
			return err
		}

		from := model.Location{
			SourceID: task.SourceId(),
			Path:     task.SourcePath(),
		}
		target := model.Location{
			SourceID: task.TargetSourceId(),
			Path:     task.TargetPath(),
		}
		if err := w.enqueue(ctx, taskID, from, target, "", "preserve"); err != nil {
			return err
		}
		w.notify()
		return nil
	}

	if len(sources) == 0 || !webdav.ValidPath(to.Path) {
		return model.ErrInvalid
	}

	type pendingJob struct {
		from   model.Location
		target model.Location
		src    *model.Source
		dst    *model.Source
	}

	pending := make([]pendingJob, 0, len(sources))
	for _, from := range sources {
		if from.Path == "" || from.Path == "." {
			return model.ErrInvalid
		}
		target := model.Location{
			SourceID: to.SourceID,
			Path:     path.Join(to.Path, path.Base(from.Path)),
		}
		a, b, err := w.pair(ctx, from, target)
		if err != nil {
			return err
		}
		pending = append(pending, pendingJob{
			from:   from,
			target: target,
			src:    a,
			dst:    b,
		})
	}

	for _, item := range pending {
		if err := w.createQueuedJob(ctx, "", item.from, item.target, item.src.Name(), item.dst.Name(), "", "preserve"); err != nil {
			return err
		}
	}
	w.notify()
	return nil
}

func (w *Workspace) enqueue(ctx context.Context, taskID string, from, to model.Location, retryOf, policy string) error {
	a, b, err := w.pair(ctx, from, to)
	if err != nil {
		return err
	}
	return w.createQueuedJob(ctx, taskID, from, to, a.Name(), b.Name(), retryOf, policy)
}

func (w *Workspace) createQueuedJob(ctx context.Context, taskID string, from, to model.Location, sourceName, targetName, retryOf, policy string) error {
	job, err := model.NewTransfer(model.CreateTransferInput{
		TaskId:         taskID,
		SourceId:       from.SourceID,
		SourcePath:     from.Path,
		TargetSourceId: to.SourceID,
		TargetPath:     to.Path,
		Status:         "queued",
		UpdatedMs:      time.Now().UnixMilli(),
		DetailsJson:    "[]",
		SourceName:     sourceName,
		TargetName:     targetName,
		Policy:         policy,
		RetryOf:        retryOf,
	})
	if err != nil {
		return err
	}
	_, err = w.transfers.CreateTransfer(ctx, job)
	return mapRepoError(err)
}

func (w *Workspace) notify() {
	select {
	case w.wake <- struct{}{}:
	default:
	}
}

func (w *Workspace) Cancel(ctx context.Context, id string) error {
	w.mu.Lock()
	defer w.mu.Unlock()

	if active := w.running[id]; active != nil {
		active.cancel()
		return nil
	}

	job, err := w.transfers.GetTransfer(ctx, model.TransferID(id))
	if err != nil {
		return mapRepoError(err)
	}

	if job.Status() != "queued" {
		return model.ErrInvalid
	}

	snap := job.Snapshot()
	snap.Status = "canceled"
	return mapRepoError(w.updateTransfer(ctx, &snap))
}

func (w *Workspace) Retry(ctx context.Context, id string) error {
	j, err := w.transfers.GetTransfer(ctx, model.TransferID(id))
	if err != nil {
		return mapRepoError(err)
	}

	if j.IsActive() || j.Status() == "done" {
		return model.ErrInvalid
	}

	from := model.Location{
		SourceID: j.SourceId(),
		Path:     j.SourcePath(),
	}
	to := model.Location{
		SourceID: j.TargetSourceId(),
		Path:     j.TargetPath(),
	}

	if j.TaskId() != "" {
		if err := w.taskIdle(ctx, j.TaskId()); err != nil {
			return err
		}

		t, err := w.tasks.GetTask(ctx, model.TaskID(j.TaskId()))
		if err != nil {
			return mapRepoError(err)
		}

		taskSource := model.Location{
			SourceID: t.SourceId(),
			Path:     t.SourcePath(),
		}
		taskTarget := model.Location{
			SourceID: t.TargetSourceId(),
			Path:     t.TargetPath(),
		}
		if !from.Equal(taskSource) || !to.Equal(taskTarget) {
			return model.ErrTaskLocationChanged
		}
	}

	policy := j.Policy()
	if j.Status() != "conflict" && j.TaskId() == "" {
		policy = "resume"
	}

	if err := w.enqueue(ctx, j.TaskId(), from, to, string(j.ID()), policy); err != nil {
		return err
	}
	w.notify()
	return nil
}

type scheduledJob struct {
	job *model.TransferSnapshot
	run context.Context
}

func (w *Workspace) transferDirection(ctx context.Context, targetSourceID string) transferDirection {
	src, err := w.sources.GetSource(ctx, model.SourceID(targetSourceID))
	if err == nil && !src.IsLocal() {
		return directionUpload
	}
	return directionDownload
}

func directionLimit(dir transferDirection) int {
	if dir == directionUpload {
		return maxUploadConcurrency
	}
	return maxDownloadConcurrency
}

func cleanTransferPath(p string) string {
	p = strings.TrimSpace(p)
	if p == "" || p == "." {
		return "."
	}
	return path.Clean(strings.TrimPrefix(p, "/"))
}

func targetPathsOverlap(sourceID, a, targetID, b string) bool {
	if sourceID != targetID {
		return false
	}

	pa := cleanTransferPath(a)
	pb := cleanTransferPath(b)
	if pa == "." || pb == "." || pa == pb {
		return true
	}
	return strings.HasPrefix(pa, pb+"/") || strings.HasPrefix(pb, pa+"/")
}

func (w *Workspace) hasTargetConflict(targetSourceID, targetPath string) bool {
	for _, active := range w.running {
		if active.snap == nil {
			continue
		}
		if targetPathsOverlap(active.snap.TargetSourceId, active.snap.TargetPath, targetSourceID, targetPath) {
			return true
		}
	}
	return false
}

func (w *Workspace) nextBatch(ctx context.Context) ([]scheduledJob, error) {
	w.mu.Lock()
	defer w.mu.Unlock()

	jobs, err := w.listAllTransfers(ctx)
	if err != nil {
		return nil, err
	}

	counts := map[transferDirection]int{}
	for _, active := range w.running {
		counts[active.direction]++
	}

	var started []scheduledJob
	// ListTransfers returns newest first; process queued jobs in FIFO order.
	slices.Reverse(jobs)
	for _, j := range jobs {
		if j.Status() != "queued" {
			continue
		}

		dir := w.transferDirection(ctx, j.TargetSourceId())
		if counts[dir] >= directionLimit(dir) {
			continue
		}
		if w.hasTargetConflict(j.TargetSourceId(), j.TargetPath()) {
			continue
		}

		snap := j.Snapshot()
		snap.Status = "running"
		snap.Phase = "scan"
		if err := w.updateTransfer(ctx, &snap); err != nil {
			return started, err
		}

		runCtx, cancel := context.WithCancel(ctx)
		w.running[string(snap.ID)] = &activeTransfer{
			snap:      cloneTransferSnapshot(&snap),
			cancel:    cancel,
			direction: dir,
		}
		counts[dir]++
		started = append(started, scheduledJob{
			job: &snap,
			run: runCtx,
		})
	}
	return started, nil
}

func (w *Workspace) reportFailure(err error) {
	select {
	case w.failure <- err:
	default:
	}
}

func (w *Workspace) Failure() <-chan error {
	return w.failure
}

func (w *Workspace) worker(ctx context.Context) {
	defer close(w.done)

	for ctx.Err() == nil {
		batch, err := w.nextBatch(ctx)
		for _, item := range batch {
			w.wg.Add(1)
			go w.runJob(ctx, item.job, item.run)
		}
		if err != nil {
			w.reportFailure(err)
			return
		}

		select {
		case <-ctx.Done():
			return
		case <-w.wake:
		}
	}
}

func (w *Workspace) runJob(ctx context.Context, job *model.TransferSnapshot, run context.Context) {
	defer w.wg.Done()

	var details []string
	if existing := model.RebuildTransfer(*job).Details(); len(existing) > 0 {
		details = existing
	}
	r := transfer{
		job:       job,
		details:   details,
		workspace: w,
	}
	r.execute(run)
	job.DetailsJson = model.EncodeDetails(r.details)

	w.mu.Lock()
	switch {
	case ctx.Err() != nil:
		job.Status = "interrupted"
	case run.Err() != nil:
		job.Status = "canceled"
	case job.Failed > 0:
		job.Status = "failed"
	case job.Conflicts > 0:
		job.Status = "conflict"
	default:
		job.Status = "done"
	}
	id := string(job.ID)
	if active := w.running[id]; active != nil {
		active.cancel()
		delete(w.running, id)
	}
	persistCtx := context.WithoutCancel(ctx)
	err := w.updateTransfer(persistCtx, job)
	if err == nil && !model.RebuildTransfer(*job).IsActive() {
		err = w.pruneFinished(persistCtx, false)
	}
	w.mu.Unlock()
	if err != nil {
		w.reportFailure(err)
		return
	}
	w.notify()
}
