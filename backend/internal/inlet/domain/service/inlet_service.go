package service

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

type CredentialVault interface {
	Seal(plaintext, aad []byte) []byte
	Open(ciphertext, aad []byte) ([]byte, error)
}

//go:generate mockgen -destination=mocks/inlet_service.go -package=mocks . IInletService
type IInletService interface {
	Overview(ctx context.Context) (*model.WorkspaceOverview, error)
	AddRoot(ctx context.Context, dir string) error
	Connect(ctx context.Context, in model.ConnectInput) error
	Remove(ctx context.Context, id string) error

	Files(ctx context.Context, loc model.Location) ([]*model.FileEntry, error)
	Create(ctx context.Context, loc model.Location) error
	Rename(ctx context.Context, loc model.Location, name string) error
	Delete(ctx context.Context, loc model.Location) error

	SaveTask(ctx context.Context, in model.TaskInput) error
	DeleteTask(ctx context.Context, id string) error

	Enqueue(ctx context.Context, taskID string, sources []model.Location, to model.Location) error
	Transfers(ctx context.Context, before, task string, limit int) (*model.TransferList, error)
	Cancel(ctx context.Context, id string) error
	Retry(ctx context.Context, id string) error
	Clear(ctx context.Context, id string, finished bool) error
	Close() error
}

var _ IInletService = (*Workspace)(nil)
