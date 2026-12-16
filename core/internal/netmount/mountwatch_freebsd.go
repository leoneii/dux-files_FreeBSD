package netmount

import "golang.org/x/sys/unix"

type tableWatch struct {
	kq   int
	wake int
	stop int
}

// EVFILT_FS reports mount and unmount; the kernel has no mount table to poll.
func watchMountTable() (*tableWatch, error) {
	kq, err := unix.Kqueue()
	if err != nil {
		return nil, err
	}
	var pipe [2]int
	if err := unix.Pipe2(pipe[:], unix.O_CLOEXEC); err != nil {
		_ = unix.Close(kq)
		return nil, err
	}

	watches := []unix.Kevent_t{
		{Filter: unix.EVFILT_FS, Flags: unix.EV_ADD | unix.EV_CLEAR},
		{Ident: uint64(pipe[0]), Filter: unix.EVFILT_READ, Flags: unix.EV_ADD},
	}
	if _, err := unix.Kevent(kq, watches, nil, nil); err != nil {
		_ = unix.Close(kq)
		_ = unix.Close(pipe[0])
		_ = unix.Close(pipe[1])
		return nil, err
	}
	return &tableWatch{kq: kq, wake: pipe[0], stop: pipe[1]}, nil
}

func (w *tableWatch) waitForChange() bool {
	received := make([]unix.Kevent_t, 2)
	for {
		count, err := unix.Kevent(w.kq, nil, received, nil)
		switch {
		case err == unix.EINTR:
			continue
		case err != nil:
			return false
		case count == 0:
			continue
		}
		for _, event := range received[:count] {
			if event.Filter == unix.EVFILT_READ {
				return false
			}
		}
		return true
	}
}

func (w *tableWatch) Stop() {
	_ = unix.Close(w.stop)
}

func (w *tableWatch) release() {
	_ = unix.Close(w.kq)
	_ = unix.Close(w.wake)
}
