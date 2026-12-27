//go:build windows

package gateway

import "os"

func providerKeyOwnedByCurrentUser(os.FileInfo) bool { return false }
