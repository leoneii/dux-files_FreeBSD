package helper

import (
	"errors"

	"golang.org/x/sys/unix"

	dhelper "github.com/duxlabs-dev/dux-go/elevate/helper"
)

func renameAt(fromParent int, fromName string, toParent int, toName string, noReplace bool) error {
	var flags uint
	if noReplace {
		flags = unix.RENAME_NOREPLACE
	}
	err := unix.Renameat2(fromParent, fromName, toParent, toName, flags)
	if noReplace && (errors.Is(err, unix.EINVAL) || errors.Is(err, unix.ENOSYS)) {
		return renameatIfAbsent(fromParent, fromName, toParent, toName)
	}
	return err
}

// fchmodat has no AT_SYMLINK_NOFOLLOW on Linux, hence the O_PATH fd and /proc
func chmodAt(dirfd int, name string, mode uint32) error {
	fd, err := dhelper.OpenNoSymlinks(dirfd, name, unix.O_PATH, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)

	return unix.Chmod(dhelper.ProcPath(fd), mode)
}
