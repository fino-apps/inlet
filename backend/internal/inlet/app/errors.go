package app

import (
	"errors"
	"io/fs"

	"github.com/fino-io/core/go/fino/core"
)

func publicError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, fs.ErrExist):
		return core.NewBadRequestError("同名文件或目录已存在")
	case errors.Is(err, fs.ErrPermission):
		return core.NewBadRequestError("请为 DSM 系统内部用户 inlet 授予共享文件夹读写权限")
	case errors.Is(err, fs.ErrNotExist):
		return core.NewBadRequestError("文件或目录不存在，请刷新")
	default:
		return core.NewBadRequestError("%s", err.Error())
	}
}
