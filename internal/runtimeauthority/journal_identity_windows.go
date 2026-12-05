//go:build windows

package runtimeauthority

import (
	"fmt"
	"os"

	"golang.org/x/sys/windows"
)

func journalFileIdentity(path string, original os.FileInfo) (uint64, uint64, error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, 0, err
	}
	defer f.Close()
	opened, err := f.Stat()
	if err != nil {
		return 0, 0, err
	}
	if !os.SameFile(original, opened) {
		return 0, 0, fmt.Errorf("runtimeauthority: journal changed during identity check")
	}
	var info windows.ByHandleFileInformation
	if err := windows.GetFileInformationByHandle(windows.Handle(f.Fd()), &info); err != nil {
		return 0, 0, err
	}
	id := uint64(info.FileIndexHigh)<<32 | uint64(info.FileIndexLow)
	return uint64(info.VolumeSerialNumber), id, nil
}
