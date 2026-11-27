//go:build !linux && !darwin

package workspace

import "os"

func supported() bool              { return false }
func tryLock(*os.File, bool) error { return ErrUnsupported }
func unlock(*os.File) error        { return ErrUnsupported }

func openDirectory(string) (*os.File, error) { return nil, ErrUnsupported }
