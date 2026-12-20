package service

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/internal/inlet/domain/repo"
	"github.com/fino-io/core/go/fino/core"
)

const (
	historyRetentionDays   = 30
	maxDownloadConcurrency = 3
	maxUploadConcurrency   = 3
)

type transferDirection string

const (
	directionDownload transferDirection = "download"
	directionUpload   transferDirection = "upload"
)

type activeTransfer struct {
	snap      *model.TransferSnapshot
	bytes     *atomic.Int64
	cancel    context.CancelFunc
	direction transferDirection
}

var transferUpdateMask = []string{
	"status",
	"updatedMs",
	"bytes",
	"total",
	"copied",
	"skipped",
	"conflicts",
	"failed",
	"detailsJson",
	"current",
	"phase",
	"fileSize",
	"fileBytes",
	"updateTime",
}

type WorkspaceDeps struct {
	Sources      repo.ISourceRepo
	Tasks        repo.ITaskRepo
	Transfers    repo.ITransferRepo
	Fingerprints repo.IFingerprintRepo
	Vault        CredentialVault
	LocalRoot    string
}

type Workspace struct {
	sources      repo.ISourceRepo
	tasks        repo.ITaskRepo
	transfers    repo.ITransferRepo
	fingerprints repo.IFingerprintRepo
	vault        CredentialVault
	localRoot    string
	wake         chan struct{}
	stop         context.CancelFunc
	done         chan struct{}
	failure      chan error
	wg           sync.WaitGroup
	mu           sync.Mutex
	running      map[string]*activeTransfer
}

func NewWorkspace(ctx context.Context, deps WorkspaceDeps) (*Workspace, error) {
	if deps.Sources == nil || deps.Tasks == nil || deps.Transfers == nil || deps.Fingerprints == nil {
		return nil, errors.New("workspace repositories are required")
	}

	if deps.Vault == nil {
		return nil, errors.New("credential vault is required")
	}

	ctx, stop := context.WithCancel(ctx)
	w := &Workspace{
		sources:      deps.Sources,
		tasks:        deps.Tasks,
		transfers:    deps.Transfers,
		fingerprints: deps.Fingerprints,
		vault:        deps.Vault,
		localRoot:    deps.LocalRoot,
		wake:         make(chan struct{}, 1),
		stop:         stop,
		done:         make(chan struct{}),
		failure:      make(chan error, 1),
		running:      make(map[string]*activeTransfer),
	}

	if err := w.recoverInterrupted(ctx); err != nil {
		stop()
		return nil, err
	}

	if err := w.pruneFinished(ctx, false); err != nil {
		stop()
		return nil, err
	}

	go w.worker(ctx)
	return w, nil
}

func (w *Workspace) Close() error {
	w.stop()
	<-w.done
	w.wg.Wait()
	return nil
}

func (w *Workspace) recoverInterrupted(ctx context.Context) error {
	jobs, err := w.listAllTransfers(ctx)
	if err != nil {
		return err
	}
	for _, job := range jobs {
		if job.Status() != "running" {
			continue
		}
		snap := job.Snapshot()
		snap.Status = "interrupted"
		details := append(job.Details(), "服务中断，请核对目标后重试")
		snap.DetailsJson = model.EncodeDetails(details)
		if err := w.updateTransfer(ctx, &snap); err != nil {
			return err
		}
	}
	return nil
}

func (w *Workspace) listAllSources(ctx context.Context) ([]*model.Source, error) {
	var all []*model.Source
	token := ""
	for {
		page, err := w.sources.ListSources(ctx, model.ListSourceQuery{
			PageSize:       100,
			PageToken:      token,
			SkipTotalCount: true,
		})
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextPageToken == "" {
			return all, nil
		}
		token = page.NextPageToken
	}
}

func (w *Workspace) listAllTasks(ctx context.Context) ([]*model.Task, error) {
	var all []*model.Task
	token := ""
	for {
		page, err := w.tasks.ListTasks(ctx, model.ListTaskQuery{
			PageSize:       100,
			PageToken:      token,
			SkipTotalCount: true,
		})
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextPageToken == "" {
			return all, nil
		}
		token = page.NextPageToken
	}
}

func (w *Workspace) listAllTransfers(ctx context.Context) ([]*model.Transfer, error) {
	var all []*model.Transfer
	token := ""
	for {
		page, err := w.transfers.ListTransfers(ctx, model.ListTransferQuery{
			PageSize:       100,
			PageToken:      token,
			SkipTotalCount: true,
		})
		if err != nil {
			return nil, err
		}
		all = append(all, page.Items...)
		if page.NextPageToken == "" {
			return all, nil
		}
		token = page.NextPageToken
	}
}

func (w *Workspace) updateTransfer(ctx context.Context, snap *model.TransferSnapshot) error {
	now := time.Now()
	snap.UpdatedMs = now.UnixMilli()
	snap.UpdateTime = core.FromTime(now)
	return w.transfers.UpdateTransfer(ctx, model.RebuildTransfer(*snap), transferUpdateMask)
}

func (w *Workspace) pruneFinished(ctx context.Context, all bool) error {
	jobs, err := w.listAllTransfers(ctx)
	if err != nil {
		return err
	}
	cutoff := time.Now().AddDate(0, 0, -historyRetentionDays).UnixMilli()
	for _, job := range jobs {
		if job.IsActive() {
			continue
		}
		if !all && job.UpdatedMs() >= cutoff {
			continue
		}
		if err := w.transfers.DeleteTransfer(ctx, job.ID()); err != nil {
			return err
		}
	}
	return nil
}

func mapRepoError(err error) error {
	if err == nil {
		return nil
	}
	if core.IsNotFoundError(err) {
		return model.ErrNotFound
	}
	if core.IsAlreadyExistsError(err) {
		return model.ErrNameConflict
	}
	return err
}

func cloneTransferSnapshot(snap *model.TransferSnapshot) *model.TransferSnapshot {
	if snap == nil {
		return nil
	}
	cp := *snap
	return &cp
}
