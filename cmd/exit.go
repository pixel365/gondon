package cmd

import (
	"context"
	"errors"

	"github.com/pixel365/gondon/internal/docker"
)

const (
	exitSuccess = 0
	exitFailure = 1

	exitCancelled = 130

	minimumExitStatus = 1
	maximumExitStatus = 255
)

func ExitCode(err error) int {
	if err == nil {
		return exitSuccess
	}
	if status, found := docker.ExitStatus(err); found {
		return normalizedExitStatus(status)
	}
	if errors.Is(err, context.Canceled) {
		return exitCancelled
	}

	return exitFailure
}

func normalizedExitStatus(status int) int {
	if status < minimumExitStatus || status > maximumExitStatus {
		return exitFailure
	}

	return status
}
