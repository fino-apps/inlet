package repo

import (
	"context"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
)

//go:generate mockgen -destination=mocks/fingerprint.go -package=mocks . IFingerprintRepo
type IFingerprintRepo interface {
	GetFingerprint(ctx context.Context, id model.FingerprintID) (*model.Fingerprint, error)
	ListFingerprints(ctx context.Context, query model.ListFingerprintQuery) (model.ListFingerprintResult, error)
	CreateFingerprint(ctx context.Context, entity *model.Fingerprint) (*model.Fingerprint, error)
	UpdateFingerprint(ctx context.Context, entity *model.Fingerprint, updateMask []string) error
	DeleteFingerprint(ctx context.Context, id model.FingerprintID) error
}
