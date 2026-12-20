package app

import (
	"context"
	"errors"
	"io/fs"

	"github.com/fino-apps/inlet/backend/internal/inlet/domain/model"
	"github.com/fino-apps/inlet/backend/pkg/errcode"
	"github.com/fino-io/finokit/logs"
)

func classifyError(err error) (error, string, bool) {
	switch {
	case errors.Is(err, model.ErrNotFound), errors.Is(err, fs.ErrNotExist):
		return errcode.WrapInletNotFound(err), "not_found", true
	case errors.Is(err, model.ErrInvalid):
		return errcode.WrapInletInvalidArgument(err), "invalid_argument", true
	case errors.Is(err, model.ErrBusy):
		return errcode.WrapInletBusy(err), "busy", true
	case errors.Is(err, model.ErrNameConflict):
		return errcode.WrapInletNameConflict(err), "name_conflict", true
	case errors.Is(err, fs.ErrExist):
		return errcode.WrapInletConflict(err), "conflict", true
	case errors.Is(err, model.ErrDenied), errors.Is(err, fs.ErrPermission):
		return errcode.WrapInletPermissionDenied(err), "permission_denied", true
	case errors.Is(err, model.ErrPasswordRequired):
		return errcode.WrapInletPasswordRequired(err), "password_required", true
	case errors.Is(err, model.ErrTaskLocationChanged):
		return errcode.WrapInletTaskLocationChanged(err), "task_location_changed", true
	case errors.Is(err, model.ErrSecretKeyInvalid):
		return errcode.WrapInletCredentialKeyInvalid(err), "credential_key_invalid", false
	default:
		return errcode.WrapInletOperationFailed(err), "", false
	}
}

func mapError(ctx context.Context, op string, err error) error {
	if err == nil {
		return nil
	}

	mapped, reason, expected := classifyError(err)
	if expected {
		logs.Ctx(ctx).Warnw("failed to "+op, "reason", reason, "error", err)
		return mapped
	}

	if reason != "" {
		logs.Ctx(ctx).Errorw("failed to "+op, "reason", reason, "error", err)
		return mapped
	}

	logs.Ctx(ctx).Errorw("failed to "+op, "error", err)
	return mapped
}
