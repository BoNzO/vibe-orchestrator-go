//go:build !linux && !darwin

package workspace

import "os"

func candidateSameDevice(a, b os.FileInfo) bool       { return false }
func candidateRegular(st os.FileInfo) bool            { return false }
func openCandidateFile(path string) (*os.File, error) { return nil, ErrUnsupported }
