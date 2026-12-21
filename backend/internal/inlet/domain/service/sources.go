package service

import (
	"context"
	"slices"
	"strings"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/nas"
	"github.com/fino-apps/inlet/backend/internal/inlet/infra/webdav"
	"github.com/fino-io/core/go/fino/core"
	"github.com/google/uuid"
)

var sourceUpdateMask = []string{
	"name",
	"path",
	"url",
	"username",
	"sealedSecret",
	"updateTime",
}

func (w *Workspace) shares() []string {
	return nas.Shares(w.localRoot)
}

func (w *Workspace) Overview(ctx context.Context) (*model.WorkspaceOverview, error) {
	sources, err := w.listAllSources(ctx)
	if err != nil {
		return nil, err
	}

	tasks, err := w.listAllTasks(ctx)
	if err != nil {
		return nil, err
	}

	items := make([]model.SourceItem, 0, len(sources))
	for _, src := range sources {
		access := ""
		if src.IsLocal() {
			access = nas.Access(src.Path())
		}
		items = append(items, model.SourceItem{
			Source: src,
			Access: access,
		})
	}

	return &model.WorkspaceOverview{
		Shares:  w.shares(),
		Sources: items,
		Tasks:   tasks,
	}, nil
}

func (w *Workspace) AddRoot(ctx context.Context, dir string) error {
	if !slices.Contains(w.shares(), dir) || nas.Access(dir) == "denied" {
		return model.ErrDenied
	}

	root, err := openRoot(dir)
	if err != nil {
		return model.ErrDenied
	}
	defer func() { _ = root.Close() }()

	id := model.SourceID("nas:" + dir)
	if err := w.ensureUniqueSourceName(ctx, id, dir); err != nil {
		return err
	}

	now := core.Now()
	src := model.RebuildSource(model.SourceSnapshot{
		ID:         id,
		Name:       dir,
		Path:       dir,
		CreateTime: now,
		UpdateTime: now,
	})
	_, err = w.sources.CreateSource(ctx, src)
	return mapRepoError(err)
}

func (w *Workspace) unsealSecret(src *model.Source) (string, error) {
	if src == nil || len(src.SealedSecret()) == 0 {
		return "", model.ErrSecretKeyInvalid
	}

	plain, err := w.vault.Open(src.SealedSecret(), []byte(src.ID()))
	if err != nil {
		return "", model.ErrSecretKeyInvalid
	}
	return string(plain), nil
}

func (w *Workspace) Connect(ctx context.Context, in model.ConnectInput) error {
	name := strings.TrimSpace(in.Name)
	rawURL := strings.TrimSpace(in.URL)
	password := in.Password
	if name == "" || in.Username == "" || rawURL == "" {
		return model.ErrInvalid
	}

	var previous *model.Source
	id := model.SourceID(in.ID)
	if id == "" {
		id = model.SourceID(uuid.NewString())
	} else {
		var err error
		previous, err = w.sources.GetSource(ctx, id)
		if err != nil {
			return mapRepoError(err)
		}

		if previous.IsLocal() {
			return model.ErrInvalid
		}

		if password == "" {
			if previous.Url() != rawURL || previous.Username() != in.Username {
				return model.ErrPasswordRequired
			}
			password, err = w.unsealSecret(previous)
			if err != nil {
				return err
			}
		}
	}

	if password == "" {
		return model.ErrInvalid
	}

	client, err := webdav.NewClient(webdav.Credentials{
		URL:      rawURL,
		Username: in.Username,
		Password: password,
	})
	if err != nil {
		return err
	}

	if _, err = client.List(ctx, "."); err != nil {
		return err
	}

	changed := false
	if previous != nil {
		latest, err := w.sources.GetSource(ctx, id)
		if err != nil {
			return mapRepoError(err)
		}
		if !latest.Equal(previous) {
			return model.ErrBusy
		}

		changed = previous.Url() != rawURL || previous.Username() != in.Username
		if err := w.checkSourceIdle(ctx, string(id), changed); err != nil {
			return err
		}

		if changed {
			// Old transfer snapshots must never be retried against a different account.
			if err := w.sources.DeleteSource(ctx, id); err != nil {
				return mapRepoError(err)
			}
			id = model.SourceID(uuid.NewString())
		}
	}

	if err := w.ensureUniqueSourceName(ctx, id, name); err != nil {
		return err
	}

	sealed := w.vault.Seal([]byte(password), []byte(id))
	now := core.Now()
	if previous == nil || changed {
		src := model.RebuildSource(model.SourceSnapshot{
			ID:           id,
			Name:         name,
			Url:          rawURL,
			Username:     in.Username,
			SealedSecret: sealed,
			CreateTime:   now,
			UpdateTime:   now,
		})
		_, err = w.sources.CreateSource(ctx, src)
		return mapRepoError(err)
	}

	snap := previous.Snapshot()
	snap.Name = name
	snap.Url = rawURL
	snap.Username = in.Username
	snap.SealedSecret = sealed
	snap.UpdateTime = now
	return mapRepoError(w.sources.UpdateSource(ctx, model.RebuildSource(snap), sourceUpdateMask))
}

func (w *Workspace) checkSourceIdle(ctx context.Context, id string, checkTasks bool) error {
	if checkTasks {
		tasks, err := w.listAllTasks(ctx)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			if t.SourceId() == id || t.TargetSourceId() == id {
				return model.ErrBusy
			}
		}
	}

	jobs, err := w.listAllTransfers(ctx)
	if err != nil {
		return err
	}
	for _, j := range jobs {
		if j.IsActive() && (j.SourceId() == id || j.TargetSourceId() == id) {
			return model.ErrBusy
		}
	}
	return nil
}

func (w *Workspace) Remove(ctx context.Context, id string) error {
	if err := w.checkSourceIdle(ctx, id, true); err != nil {
		return err
	}
	return mapRepoError(w.sources.DeleteSource(ctx, model.SourceID(id)))
}

func (w *Workspace) ensureUniqueSourceName(ctx context.Context, id model.SourceID, name string) error {
	sources, err := w.listAllSources(ctx)
	if err != nil {
		return err
	}
	for _, item := range sources {
		if item.ID() != id && strings.EqualFold(name, item.Name()) {
			return model.ErrNameConflict
		}
	}
	return nil
}

func (w *Workspace) ensureUniqueTaskName(ctx context.Context, id model.TaskID, name string) error {
	tasks, err := w.listAllTasks(ctx)
	if err != nil {
		return err
	}
	for _, item := range tasks {
		if item.ID() != id && strings.EqualFold(name, item.Name()) {
			return model.ErrNameConflict
		}
	}
	return nil
}
