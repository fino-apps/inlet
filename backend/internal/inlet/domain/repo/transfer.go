package repo

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

//go:generate mockgen -destination=mocks/transfer.go -package=mocks . ITransferRepo
type ITransferRepo interface {
	GetTransfer(ctx context.Context, id model.TransferID) (*model.Transfer, error)
	ListTransfers(ctx context.Context, query model.ListTransferQuery) (model.ListTransferResult, error)
	CreateTransfer(ctx context.Context, entity *model.Transfer) (*model.Transfer, error)
	UpdateTransfer(ctx context.Context, entity *model.Transfer, updateMask []string) error
	DeleteTransfer(ctx context.Context, id model.TransferID) error
}
