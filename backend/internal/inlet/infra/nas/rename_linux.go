package nas

import "golang.org/x/sys/unix"

func rename(fd int, from, to string) error {
	return unix.Renameat2(fd, from, fd, to, unix.RENAME_NOREPLACE)
}
