package workspace

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

const AdmissionsMarker = "ADMISSIONS_SUSPENDED"
const RestoreMarker = "RESTORED_ARCHIVE"

// CheckAdmissions refuses managed personal lifecycle starts while the host
// state is suspended or unverifiable. The caller must hold the state lease.
func CheckAdmissions(state string) error {
	for _, marker := range []string{AdmissionsMarker, RestoreMarker} {
		if _, err := os.Lstat(filepath.Join(state, marker)); !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("workspace: admissions suspended or unverifiable (%s)", marker)
		}
	}
	return nil
}
