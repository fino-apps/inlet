package repo

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

//go:generate mockgen -destination=mocks/source.go -package=mocks . ISourceRepo
type ISourceRepo interface {
	GetSource(ctx context.Context, id model.SourceID) (*model.Source, error)
	ListSources(ctx context.Context, query model.ListSourceQuery) (model.ListSourceResult, error)
	CreateSource(ctx context.Context, entity *model.Source) (*model.Source, error)
	UpdateSource(ctx context.Context, entity *model.Source, updateMask []string) error
	DeleteSource(ctx context.Context, id model.SourceID) error
}
