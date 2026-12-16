package fileops

// FreeBSD has no renameat2, so the check and the rename cannot be one step.
func renameNoReplace(from, to string) error {
	return renameIfAbsent(from, to)
}
