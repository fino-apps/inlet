package service

import (
	"context"
	"strings"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	"github.com/fino-io/core/go/fino/core"
)

var taskUpdateMask = []string{
	"name",
	"sourceId",
	"sourcePath",
	"targetSourceId",
	"targetPath",
	"updateTime",
}

func (w *Workspace) pair(ctx context.Context, from, to model.Location) (*model.Source, *model.Source, error) {
	if !webdav.ValidPath(from.Path) || !webdav.ValidPath(to.Path) || !nas.Visible(from.Path) || !nas.Visible(to.Path) {
		return nil, nil, model.ErrInvalid
	}

	a, err := w.sources.GetSource(ctx, model.SourceID(from.SourceID))
	if err != nil {
		return nil, nil, mapRepoError(err)
	}

	b, err := w.sources.GetSource(ctx, model.SourceID(to.SourceID))
	if err != nil {
		return nil, nil, mapRepoError(err)
	}

	if a.IsLocal() == b.IsLocal() {
		return nil, nil, model.ErrInvalid
	}

	if b.IsLocal() && nas.Access(b.Path()) != "read-write" {
		return nil, nil, model.ErrDenied
	}

	return a, b, nil
}

func (w *Workspace) taskIdle(ctx context.Context, id string) error {
	jobs, err := w.listAllTransfers(ctx)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.TaskId() == id && j.IsActive() {
			return model.ErrBusy
		}
	}
	return nil
}

func (w *Workspace) SaveTask(ctx context.Context, in model.TaskInput) error {
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return model.ErrInvalid
	}

	if _, _, err := w.pair(ctx, in.Source, in.Target); err != nil {
		return err
	}

	if in.ID == "" {
		if err := w.ensureUniqueTaskName(ctx, "", name); err != nil {
			return err
		}
		task, err := model.NewTask(model.CreateTaskInput{
			Name:           name,
			SourceId:       in.Source.SourceID,
			SourcePath:     in.Source.Path,
			TargetSourceId: in.Target.SourceID,
			TargetPath:     in.Target.Path,
		})
		if err != nil {
			return err
		}
		_, err = w.tasks.CreateTask(ctx, task)
		return mapRepoError(err)
	}

	id := model.TaskID(in.ID)
	existing, err := w.tasks.GetTask(ctx, id)
	if err != nil {
		return mapRepoError(err)
	}

	if err := w.taskIdle(ctx, in.ID); err != nil {
		return err
	}

	if err := w.ensureUniqueTaskName(ctx, id, name); err != nil {
		return err
	}

	snap := existing.Snapshot()
	snap.Name = name
	snap.SourceId = in.Source.SourceID
	snap.SourcePath = in.Source.Path
	snap.TargetSourceId = in.Target.SourceID
	snap.TargetPath = in.Target.Path
	snap.UpdateTime = core.Now()
	return mapRepoError(w.tasks.UpdateTask(ctx, model.RebuildTask(snap), taskUpdateMask))
}

func (w *Workspace) DeleteTask(ctx context.Context, id string) error {
	if err := w.taskIdle(ctx, id); err != nil {
		return err
	}
	return mapRepoError(w.tasks.DeleteTask(ctx, model.TaskID(id)))
}
