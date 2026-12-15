//go:build windows

package phaseb

import "os"

func providerKeyOwnedByCurrentUser(os.FileInfo) bool { return false }
