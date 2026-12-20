package model

import "errors"

var (
	ErrNilEntity           = errors.New("entity is nil")
	ErrNotFound            = errors.New("记录不存在，请刷新后重试")
	ErrInvalid             = errors.New("请检查名称、目录和传输方向")
	ErrBusy                = errors.New("仍有任务使用此数据源，或传输正在进行")
	ErrDenied              = errors.New("请在 DSM 共享文件夹权限中为「系统内部用户」inlet 授予读写权限")
	ErrNameConflict        = errors.New("名称已被使用，请更换名称")
	ErrSecretKeyInvalid    = errors.New("连接密钥无效，请恢复原密钥")
	ErrPasswordRequired    = errors.New("更改地址或账号时请重新输入密码")
	ErrTaskLocationChanged = errors.New("任务目录已变更，请从任务列表重新运行")
)
