//go:build linux || freebsd

package fileops

import (
	"context"
	"io"
	"os"

	"golang.org/x/sys/unix"
)

var rangeChunk = 4 << 20

func (r *runner) pump(path string, in io.Reader, out io.Writer, size int64) error {
	src, dst := fileOf(in), fileOf(out)
	if src == nil || dst == nil {
		return r.stream(path, in, out)
	}
	return r.pumpFd(path, int(src.Fd()), int(dst.Fd()), size)
}

func fileOf(stream any) *os.File {
	switch file := stream.(type) {
	case *os.File:
		return file
	case *localWriter:
		return file.File
	}
	return nil
}

func (r *runner) pumpFd(path string, in, out int, size int64) error {
	if r.clone(in, out) {
		r.advance(path, 0, size)
		return nil
	}
	finished, err := r.pumpRanges(path, in, out, size)
	if finished || err != nil {
		return err
	}
	return r.stream(path, rawFile{fd: in, path: path}, rawFile{fd: out, path: path})
}

func (r *runner) pumpRanges(path string, in, out int, size int64) (bool, error) {
	copied := int64(0)
	for !r.noRange.Load() && copied < size {
		if r.job.closed() {
			return false, context.Canceled
		}
		settle := r.job.deadline(path)
		n, err := copyRange(in, out, int(min(int64(rangeChunk), size-copied)))
		settle()
		switch {
		case err != nil && copied == 0:
			r.noRange.Store(true)
			return false, nil
		case err != nil, n == 0:
			return false, nil
		}
		copied += int64(n)
		r.advance(path, 0, int64(n))
	}
	return size > 0 && copied == size, nil
}

type rawFile struct {
	fd   int
	path string
}

func (f rawFile) Read(p []byte) (int, error) {
	for {
		n, err := unix.Read(f.fd, p)
		switch {
		case err == unix.EINTR:
			continue
		case err != nil:
			return 0, &os.PathError{Op: "read", Path: f.path, Err: err}
		case n == 0:
			return 0, io.EOF
		}
		return n, nil
	}
}

func (f rawFile) Write(p []byte) (int, error) {
	written := 0
	for written < len(p) {
		n, err := unix.Write(f.fd, p[written:])
		switch {
		case err == unix.EINTR:
			continue
		case err != nil:
			return written, &os.PathError{Op: "write", Path: f.path, Err: err}
		}
		written += n
	}
	return written, nil
}
