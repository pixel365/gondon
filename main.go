package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/pixel365/gondon/cmd"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	root := cmd.NewRootCommand()
	if err := root.ExecuteContext(ctx); err != nil {
		stop()
		os.Exit(cmd.ExitCode(err))
	}
}
