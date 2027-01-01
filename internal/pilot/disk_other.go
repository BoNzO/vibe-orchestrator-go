//go:build !darwin && !linux

package pilot

import "errors"

func ExecDiskFree(string) (uint64, error) {
	return 0, errors.New("pilot: disk probe unsupported on this platform")
}
