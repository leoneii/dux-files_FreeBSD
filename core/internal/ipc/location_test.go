package ipc

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/duxlabs-dev/dux-files/core/internal/netmount"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLocationResolve(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "notes.txt")
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	t.Setenv("HOME", dir)

	out := routeAndRead(t, Request{ID: 1, Method: "location.resolve", Params: map[string]any{"text": "notes.txt", "cwd": dir}}, Deps{})
	assert.Equal(t, map[string]any{"location": map[string]any{"kind": "folder", "path": dir, "select": []any{file}}}, out["result"])

	out = routeAndRead(t, Request{ID: 2, Method: "location.resolve", Params: map[string]any{"text": "~/notes.txt"}}, Deps{})
	assert.Equal(t, map[string]any{"location": map[string]any{"kind": "folder", "path": dir, "select": []any{file}}}, out["result"])

	out = routeAndRead(t, Request{ID: 3, Method: "location.resolve", Params: map[string]any{"text": "sftp://me:pw@host/srv"}}, Deps{})
	assert.Equal(t, map[string]any{"location": map[string]any{"kind": "remote", "uri": "sftp://me@host/srv", "password": "pw", "select": []any{}}}, out["result"])
}

func TestLocationResolveErrorsCarryACode(t *testing.T) {
	dir := t.TempDir()

	out := routeAndRead(t, Request{ID: 1, Method: "location.resolve", Params: map[string]any{"text": "missing", "cwd": dir}}, Deps{})
	assert.Equal(t, "ENOENT", out["code"])
	assert.Contains(t, out["error"], filepath.Join(dir, "missing"))

	out = routeAndRead(t, Request{ID: 2, Method: "location.resolve", Params: map[string]any{"text": "~root/x", "cwd": dir}}, Deps{})
	assert.Equal(t, "EOTHERHOME", out["code"])
}

func TestLocationMissingReportsWhatIsNoLongerAFolder(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file")
	link := filepath.Join(dir, "dangling")
	unplugged := filepath.Join(dir, "media", "stick", "photos")
	require.NoError(t, os.WriteFile(file, nil, 0o644))
	require.NoError(t, os.Symlink(filepath.Join(dir, "gone"), link))

	out := routeAndRead(t, Request{ID: 1, Method: "location.missing", Params: map[string]any{"paths": []any{dir, file, link, filepath.Join(dir, "gone"), unplugged, "relative", "sftp://host/"}}}, Deps{})
	assert.Equal(t, map[string]any{"missing": []any{file, link, filepath.Join(dir, "gone")}}, out["result"])
}

func TestMissingFoldersSkipsNetworkMounts(t *testing.T) {
	mounts := netmount.MountedNetworkPaths([]netmount.Entry{
		{Path: "/", Fstype: "ext4", Source: "/dev/nvme0n1p2"},
		{Path: "/mnt/nas share", Fstype: "nfs4", Source: "nas:/export"},
		{Path: "/run/user/1000/gvfs", Fstype: "fuse.gvfsd-fuse", Source: "gvfsd-fuse"},
		{Path: "/home/me/remote", Fstype: "fuse.sshfs", Source: "me@host:"},
	})
	assert.Equal(t, []string{"/mnt/nas share", "/run/user/1000/gvfs", "/home/me/remote"}, mounts)

	dir := t.TempDir()
	gone := filepath.Join(dir, "gone")
	assert.Equal(t, []string{gone}, missingFolders([]string{gone, "/mnt/nas share/stale", "/home/me/remote/x", "/run/user/1000/gvfs/sftp:host=h"}, mounts))
	assert.Empty(t, missingFolders([]string{gone}, []string{dir}))
}
