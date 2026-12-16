package cmd

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pixel365/gondon/internal/docker"
	"github.com/pixel365/gondon/internal/provider/claude"
)

const exitedProviderStatus = 42

func TestExitCodeMapsExecutionErrors(t *testing.T) {
	for _, testCase := range []struct {
		err          error
		name         string
		wantExitCode int
	}{
		{err: nil, name: "successful run", wantExitCode: exitSuccess},
		{err: &docker.ExitError{Status: 42}, name: "provider status", wantExitCode: 42},
		{err: &docker.ExitError{Status: 137}, name: "provider killed by signal", wantExitCode: 137},
		{
			err:          fmt.Errorf("run provider: %w", &docker.ExitError{Status: 2}),
			name:         "wrapped provider status",
			wantExitCode: 2,
		},
		{
			err: errors.Join(
				&docker.ExitError{Status: 3},
				errors.New("record prepared image"),
			),
			name:         "provider status with another failure",
			wantExitCode: 3,
		},
		{
			err:          &docker.ExitError{Status: 512},
			name:         "provider status outside the process range",
			wantExitCode: exitFailure,
		},
		{
			err:          &docker.ExitError{Status: 0},
			name:         "zero in an explicit exit error",
			wantExitCode: exitFailure,
		},
		{
			err:          &docker.ExitError{Status: -1},
			name:         "negative provider status",
			wantExitCode: exitFailure,
		},
		{
			err:          &docker.ExitError{Status: maximumExitStatus},
			name:         "maximum provider status",
			wantExitCode: maximumExitStatus,
		},
		{
			err:          errors.Join(context.Canceled, &docker.ExitError{Status: exitedProviderStatus}),
			name:         "provider status survives cancellation",
			wantExitCode: exitedProviderStatus,
		},
		{
			err:          fmt.Errorf("start container: %w", context.Canceled),
			name:         "cancelled run",
			wantExitCode: exitCancelled,
		},
		{
			err:          errors.New("parse configuration"),
			name:         "configuration error",
			wantExitCode: exitFailure,
		},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			assert.Equal(t, testCase.wantExitCode, ExitCode(testCase.err))
		})
	}
}

func TestProviderExitStatusReachesProcessExitCode(t *testing.T) {
	directory := t.TempDir()
	changeWorkingDirectory(t, directory)
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	require.NoError(
		t,
		os.WriteFile(filepath.Join(directory, ".gondon.yaml"), []byte(validConfig), 0o600),
	)

	root := newRootCommand(exitingDockerClientFactory)
	root.SetArgs([]string{claude.New().Name()})
	root.SetOut(io.Discard)
	root.SetErr(io.Discard)
	root.SilenceUsage = true

	err := root.Execute()

	require.Error(t, err)
	assert.Equal(t, exitedProviderStatus, ExitCode(err))
}

// exitingDockerClient reports the exit status a provider would return inside its container.
type exitingDockerClient struct {
	availableDockerClient
}

func (exitingDockerClient) Run(context.Context, docker.RunRequest) error {
	return &docker.ExitError{Status: exitedProviderStatus}
}

func exitingDockerClientFactory() (dockerClient, error) {
	return exitingDockerClient{}, nil
}
