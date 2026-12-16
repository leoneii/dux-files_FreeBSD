package fileops

import (
	"unsafe"

	"golang.org/x/sys/unix"
)

const userNamespace = unix.EXTATTR_NAMESPACE_USER

func copyXattrs(src, dst string) error {
	size, err := unix.ExtattrListLink(src, userNamespace, 0, 0)
	if err != nil || size == 0 {
		return nil
	}

	names := make([]byte, size)
	read, err := unix.ExtattrListLink(src, userNamespace, uintptr(unsafe.Pointer(&names[0])), size)
	if err != nil {
		return nil
	}

	var failed error
	for _, name := range extattrNames(names[:read]) {
		valueSize, err := unix.ExtattrGetLink(src, userNamespace, name, 0, 0)
		if err != nil || valueSize < 0 {
			continue
		}
		value := make([]byte, valueSize)
		data := uintptr(0)
		if valueSize > 0 {
			data = uintptr(unsafe.Pointer(&value[0]))
		}
		if _, err := unix.ExtattrGetLink(src, userNamespace, name, data, valueSize); err != nil {
			continue
		}
		if _, err := unix.ExtattrSetFile(dst, userNamespace, name, data, valueSize); err != nil {
			failed = err
		}
	}
	return failed
}

// extattr_list returns each name as a length byte followed by the name, with no terminator.
func extattrNames(list []byte) []string {
	var out []string
	for i := 0; i < len(list); {
		length := int(list[i])
		i++
		if length == 0 || i+length > len(list) {
			break
		}
		out = append(out, string(list[i:i+length]))
		i += length
	}
	return out
}
