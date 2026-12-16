package docker

import (
	"errors"
	"fmt"
)

type ExitError struct {
	Status int
}

func (e *ExitError) Error() string {
	return fmt.Sprintf("container exited with status %d", e.Status)
}

func ExitStatus(err error) (int, bool) {
	if e, ok := errors.AsType[*ExitError](err); ok {
		return e.Status, true
	}

	return 0, false
}
