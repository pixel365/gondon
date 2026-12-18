package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"github.com/pixel365/gondon/internal/worktree"
)

const listWorktrees = "list"

func worktreeCommand(client dockerClientFunc) *cobra.Command {
	root := &cobra.Command{
		Use: "worktree", Short: "Review and manage retained agent worktrees", Example: "  gondon worktree list",
		Long: "Review staged, unstaged and new files. Select files and commit on the host. " +
			"Git merges transfer commits. Stop external editors before removal.",
	}
	for _, spec := range []struct {
		use, short, long, example string
		n                         int
	}{
		{listWorktrees, "List managed tasks", "Show each task, its base commit and current state.", listWorktrees, 0},

		{
			"path NAME", "Print the absolute task directory",
			"Print the verified host directory for shell scripts or navigation.",
			"path auth", 1,
		},

		{
			"diff NAME", "Review changes since task creation",
			"Compare working files to the base commit and report staged and untracked paths.",
			"diff auth", 1,
		},

		{
			"remove NAME", "Remove a verified clean worktree",
			"Check for local files and active runs before removing a task. The local branch keeps its commits.",
			"remove auth --dry-run", 1,
		},
	} {
		c := &cobra.Command{
			Use:     spec.use,
			Short:   spec.short,
			Long:    spec.long,
			Example: "  gondon worktree " + spec.example,
			Args:    cobra.ExactArgs(spec.n),
		}
		c.RunE = func(cmd *cobra.Command, args []string) error { return manageWorktree(cmd, args, client) }
		if c.Name() == "remove" {
			c.Flags().Bool("dry-run", false, "Check removal and report blockers")
		}
		root.AddCommand(c)
	}
	return root
}

func manageWorktree(cmd *cobra.Command, args []string, client dockerClientFunc) error {
	ctx := cmd.Context()
	s, err := worktree.Open(ctx, false)
	if err != nil {
		return err
	}
	if cmd.Name() == listWorktrees {
		return s.List(ctx, cmd.OutOrStdout())
	}
	name := args[0]
	if cmd.Name() == "remove" {
		return removeWorktree(cmd, s, name, client)
	}
	r, err := s.Read(name)
	if err != nil {
		return err
	}
	if cmd.Name() == "diff" {
		return s.Diff(ctx, r, cmd.OutOrStdout(), cmd.ErrOrStderr())
	}
	if _, err = s.Ready(ctx, r); err != nil {
		return err
	}
	_, err = fmt.Fprintln(cmd.OutOrStdout(), r.Path)
	return err
}

func removeWorktree(cmd *cobra.Command, s worktree.Store, name string, client dockerClientFunc) error {
	if _, err := s.Read(name); err != nil {
		return err
	}
	lock, err := s.Lock(name)
	if err != nil {
		return err
	}
	defer func() { _ = lock.Close() }()
	r, err := s.Read(name)
	if err != nil {
		return err
	}
	if r.Run != "" {
		d, err := client()
		if err != nil {
			return err
		}
		defer func() { _ = d.Close() }()
		e, ok := d.(worktree.Engine)
		if !ok {
			return fmt.Errorf("cannot verify Docker engine")
		}
		if err = s.CheckStopped(cmd.Context(), r, e); err != nil {
			return err
		}
		r.Run = ""
		r.Engine = ""
	}
	dry, _ := cmd.Flags().GetBool("dry-run")
	return s.Remove(cmd.Context(), r, dry, cmd.OutOrStdout())
}
