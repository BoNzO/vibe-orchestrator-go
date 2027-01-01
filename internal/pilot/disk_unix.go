//go:build darwin || linux

package pilot

import "golang.org/x/sys/unix"

// ExecDiskFree reports free bytes on the filesystem containing path.
func ExecDiskFree(path string) (uint64, error) {
	var st unix.Statfs_t
	if err := unix.Statfs(path, &st); err != nil {
		return 0, err
	}
	return st.Bavail * uint64(st.Bsize), nil
}
