package contracts

import (
	"fmt"
	"strings"
)

// FieldError describes one rejected field.
type FieldError struct {
	Path   string
	Reason string
}

func (e FieldError) Error() string {
	return fmt.Sprintf("%s: %s", e.Path, e.Reason)
}

// ValidationErrors is the list of all problems found in a document.
// A document is accepted only when this list is empty.
type ValidationErrors []FieldError

func (e ValidationErrors) Error() string {
	parts := make([]string, 0, len(e))
	for _, fe := range e {
		parts = append(parts, fe.Error())
	}
	return "invalid document: " + strings.Join(parts, "; ")
}

// Valid returns nil when there are no errors.
func (e ValidationErrors) Valid() error {
	if len(e) == 0 {
		return nil
	}
	return e
}
