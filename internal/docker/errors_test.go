package docker

import (
	"errors"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestExitStatusReturnsProviderStatus(t *testing.T) {
	status, found := ExitStatus(&ExitError{Status: 137})

	require.True(t, found)
	assert.Equal(t, 137, status)
}

func TestExitStatusFindsWrappedProviderStatus(t *testing.T) {
	err := errors.Join(
		fmt.Errorf("run provider: %w", &ExitError{Status: 2}),
		errors.New("record prepared image"),
	)

	status, found := ExitStatus(err)

	require.True(t, found)
	assert.Equal(t, 2, status)
}

func TestExitStatusWithoutProviderStatus(t *testing.T) {
	status, found := ExitStatus(errors.New("create container: permission denied"))

	require.False(t, found)
	assert.Equal(t, 0, status)
}

func TestExitErrorMessage(t *testing.T) {
	assert.EqualError(t, &ExitError{Status: 5}, "container exited with status 5")
}
