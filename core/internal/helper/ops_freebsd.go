package helper

import "golang.org/x/sys/unix"

func renameAt(fromParent int, fromName string, toParent int, toName string, noReplace bool) error {
	if !noReplace {
		return unix.Renameat(fromParent, fromName, toParent, toName)
	}
	return renameatIfAbsent(fromParent, fromName, toParent, toName)
}

func chmodAt(dirfd int, name string, mode uint32) error {
	return unix.Fchmodat(dirfd, name, mode, unix.AT_SYMLINK_NOFOLLOW)
}
