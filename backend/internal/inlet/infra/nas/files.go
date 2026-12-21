package nas

import (
	"errors"
	"io/fs"
	"os"
	"path"
	"strings"

	"golang.org/x/sys/unix"
)

const TempPrefix = ".inlet-part-"

func Visible(name string) bool {
	for part := range strings.SplitSeq(name, "/") {
		switch strings.ToLower(part) {
		case "@eadir", "#recycle", "#snapshot", "@tmp", "@synodrive", "@sharebin", "@appstore":
			return false
		}
		if strings.HasPrefix(part, TempPrefix) {
			return false
		}
	}
	return true
}

func Access(dir string) string {
	if unix.Access(dir, unix.R_OK|unix.X_OK) != nil {
		return "denied"
	}
	if unix.Access(dir, unix.W_OK) != nil {
		return "read-only"
	}
	return "read-write"
}

// Rename only within the opened parent. The kernel checks the destination atomically.
func Rename(root *os.Root, from, name string) error {
	if !fs.ValidPath(name) || name == "." || strings.Contains(name, "/") {
		return fs.ErrInvalid
	}
	parent, err := root.Open(path.Dir(from))
	if err != nil {
		return err
	}
	defer func() { _ = parent.Close() }()

	err = rename(int(parent.Fd()), path.Base(from), name)
	if errors.Is(err, unix.ENOSYS) || errors.Is(err, unix.EOPNOTSUPP) || errors.Is(err, unix.EINVAL) {
		return errors.New("目标文件系统不支持无覆盖重命名，请选择其他共享目录")
	}
	return err
}
