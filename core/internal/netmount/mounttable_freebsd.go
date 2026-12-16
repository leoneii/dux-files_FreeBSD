package netmount

import (
	"bytes"

	"golang.org/x/sys/unix"
)

// MNT_NOWAIT returns the cached statistics, so a stale network mount cannot
// stall the daemon while the table is read.
func hostMountTable() []Entry {
	count, err := unix.Getfsstat(nil, unix.MNT_NOWAIT)
	if err != nil || count == 0 {
		return nil
	}
	table := make([]unix.Statfs_t, count)
	count, err = unix.Getfsstat(table, unix.MNT_NOWAIT)
	if err != nil {
		return nil
	}

	out := make([]Entry, 0, count)
	for _, mount := range table[:count] {
		out = append(out, Entry{
			Path:   fieldString(mount.Mntonname[:]),
			Fstype: fieldString(mount.Fstypename[:]),
			Source: fieldString(mount.Mntfromname[:]),
		})
	}
	return out
}

func fieldString(raw []byte) string {
	if end := bytes.IndexByte(raw, 0); end >= 0 {
		return string(raw[:end])
	}
	return string(raw)
}
