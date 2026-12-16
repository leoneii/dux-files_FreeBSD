package fileops

import (
	"os"

	"golang.org/x/sys/unix"
)

// FreeBSD has no O_TMPFILE, so there is no unnamed file to link into place and
// every copy goes through the named temporary path.
type batch struct {
	src, dst string
}

func (r *runner) openBatch(string, string) (*batch, bool) { return nil, false }

func (b *batch) close() {}

func (b *batch) place(string, string) bool { return false }

func (r *runner) copyUnnamed(string, string, os.FileInfo) (bool, error) { return false, nil }

func (r *runner) clone(int, int) bool { return false }

func copyRange(int, int, int) (int, error) { return 0, unix.ENOSYS }
