package netmount

import "os"

const mountinfoPath = "/proc/self/mountinfo"

func hostMountTable() []Entry {
	table, _ := os.ReadFile(mountinfoPath)
	return parseMountinfo(string(table))
}
