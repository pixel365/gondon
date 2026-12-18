package run

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"time"

	"github.com/spf13/cobra"

	"github.com/pixel365/gondon/internal/config"
	"github.com/pixel365/gondon/internal/docker"
	"github.com/pixel365/gondon/internal/worktree"
)

const AutoName = "\x00"

type session struct {
	record worktree.Record
	lock   *os.File
	store  worktree.Store
	resume bool
}

func selectSession(cmd *cobra.Command) (*session, error) {
	flags := cmd.Root().Flags()
	if flags.Lookup("worktree") == nil {
		return nil, nil
	}
	create, _ := flags.GetStringArray("worktree")
	resume, _ := flags.GetStringArray("resume-worktree")
	if len(create)+len(resume) == 0 {
		return nil, nil
	}
	if len(create)+len(resume) != 1 {
		return nil, fmt.Errorf("specify one worktree flag")
	}
	name := append(create, resume...)[0]
	auto := name == AutoName
	if !auto {
		if err := worktree.ValidateName(name); err != nil {
			return nil, err
		}
	}
	ctx := cmd.Context()
	s, err := worktree.Open(ctx, true)
	if err != nil {
		return nil, err
	}
	if err = s.Supported(ctx, s.Source, s.Base); err != nil {
		return nil, err
	}
	if len(resume) > 0 {
		if _, err := s.Read(name); err != nil {
			return nil, err
		}
	}
	return reserve(cmd, s, name, len(resume) > 0, auto)
}

func reserve(cmd *cobra.Command, s worktree.Store, name string, resume, auto bool) (*session, error) {
	attempts := 1
	if auto {
		attempts = 8
	}

	var errs []error

	for range attempts {
		if auto {
			id, err := worktree.RandomID()
			if err != nil {
				return nil, err
			}
			name = "wt-" + id[:8]
		}
		lock, err := s.Lock(name)
		if err != nil {
			if auto {
				errs = append(errs, err)
				continue
			}
			return nil, err
		}
		t := &session{store: s, lock: lock, resume: resume, record: worktree.Record{Name: name}}
		err = t.prepare(cmd)
		if err == nil {
			return t, nil
		}

		closeErr := lock.Close()
		if closeErr != nil {
			errs = append(errs, closeErr)
		}

		if !auto {
			return nil, err
		}
		errs = append(errs, err)
	}
	return nil, fmt.Errorf("unable to reserve an automatic worktree name: %w", errors.Join(errs...))
}

func (t *session) external(p string) error {
	real, err := worktree.Canonical(p)
	if err != nil {
		return err
	}
	protected := []string{t.store.Source, t.store.Common, filepath.Dir(t.store.Trees), filepath.Dir(t.store.State)}
	for _, root := range protected {
		if worktree.Overlap(root, real) {
			return fmt.Errorf("path %q overlaps protected directory %q", p, root)
		}
	}
	return nil
}

func (t *session) checkSettings(configuration config.Config, provider string, mounts []config.Mount) error {
	dataRoot := filepath.Dir(filepath.Dir(t.store.Trees))
	stateRoot := filepath.Dir(filepath.Dir(t.store.State))
	paths := []string{
		filepath.Join(dataRoot, "providers"), filepath.Join(dataRoot, "providers", provider),
		filepath.Join(stateRoot, "network"), filepath.Join(stateRoot, "projects"),
	}
	for _, p := range paths {
		if err := t.external(p); err != nil {
			return err
		}
	}
	if audit := configuration.Network.Audit; audit != nil && audit.LogDirectory != "" {
		if err := t.external(audit.LogDirectory); err != nil {
			return err
		}
	}
	for _, m := range mounts {
		if worktree.Contains(t.store.Source, m.Source) {
			real, err := worktree.Canonical(m.Source)
			if err != nil {
				return err
			}
			if !worktree.Contains(t.store.Source, real) || worktree.Overlap(real, t.store.Common) ||
				worktree.Overlap(real, filepath.Join(t.store.Source, ".git")) {
				return fmt.Errorf("unsafe project mount %q", m.Source)
			}
		} else if err := t.external(m.Source); err != nil {
			return err
		}
	}
	return nil
}

func (t *session) run(
	cmd *cobra.Command,
	client DockerClient,
	configPath string,
	req docker.RunRequest,
	launch func(context.Context, docker.RunRequest) error,
) (result error) {
	ctx := cmd.Context()
	s := t.store
	engine, ok := client.(worktree.Engine)
	if !ok {
		return fmt.Errorf("cannot verify Docker engine")
	}
	engineID, err := engine.EngineID(ctx)
	if err != nil {
		return err
	}
	r, err := t.openCheckout(cmd, engine, configPath)
	if err != nil {
		return err
	}
	if err := t.describe(cmd, r); err != nil {
		return err
	}
	defer func() {
		_, err := fmt.Fprintf(
			cmd.ErrOrStderr(),
			"Review: gondon worktree diff %s\nContinue: gondon --config %q --resume-worktree=%s %s\n",
			r.Name,
			r.Config,
			r.Name,
			cmd.Name(),
		)
		result = errors.Join(result, err)
	}()
	req.WorkingDirectory = r.Path
	req.WorkspaceDirectory = path.Join("/workspace", s.ID, r.Name)
	if err = s.Verify(ctx, r); err != nil {
		return err
	}
	if err = s.Supported(ctx, r.Path, "HEAD"); err != nil {
		return err
	}
	if err = t.remap(r, &req); err != nil {
		return err
	}
	private, err := os.MkdirTemp(s.State, "view-")
	if err != nil {
		return err
	}
	defer func() { result = errors.Join(result, os.RemoveAll(private)) }()
	view, err := worktree.NewView(ctx, r.Path, private, r.Name)
	if err != nil {
		return err
	}
	req.Mounts = append(
		req.Mounts,
		docker.Mount{Source: view.Directory, Target: worktree.ContainerGitDirectory, ReadOnly: true},
		docker.Mount{Source: view.Objects, Target: worktree.ContainerGitDirectory + "/objects", ReadOnly: true},
		docker.Mount{Source: view.Gitfile, Target: req.WorkspaceDirectory + "/.git", ReadOnly: true},
	)
	return t.execute(ctx, launch, r, engine, engineID, req)
}

func (t *session) openCheckout(cmd *cobra.Command, engine worktree.Engine, configPath string) (worktree.Record, error) {
	r := t.record
	if t.resume {
		if r.Run != "" {
			return r, t.store.CheckStopped(cmd.Context(), r, engine)
		}
		return r, nil
	}
	if runtime.GOOS != "linux" {
		if _, err := fmt.Fprintln(
			cmd.ErrOrStderr(),
			"This platform supports worktree creation, but gondon worktree remove currently requires Linux.",
		); err != nil {
			return r, err
		}
	}
	return t.store.Create(cmd.Context(), r.Name, configPath)
}

func (t *session) execute(
	ctx context.Context,
	launch func(context.Context, docker.RunRequest) error,
	r worktree.Record,
	engine worktree.Engine,
	engineID string,
	req docker.RunRequest,
) error {
	s := t.store
	id, err := worktree.RandomID()
	if err != nil {
		return err
	}
	req.Labels = map[string]string{docker.TreeLabel: s.ID + "/" + r.Name, docker.RunLabel: id}
	r.Run = id
	r.Engine = engineID
	if err = s.Save(r); err != nil {
		return err
	}
	runErr := launch(ctx, req)
	cleanup, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	if err = s.CheckStopped(cleanup, r, engine); err == nil {
		r.Run = ""
		r.Engine = ""
		err = s.Save(r)
	}
	return errors.Join(runErr, err)
}

func (t *session) prepare(cmd *cobra.Command) error {
	ctx := cmd.Context()
	s := t.store
	name := t.record.Name
	if !t.resume {
		if err := s.Available(ctx, name); err != nil {
			if !errors.Is(err, worktree.ErrTaskExists) {
				return err
			}
			return fmt.Errorf(
				"%w (review: gondon worktree diff %s; resume: gondon --resume-worktree=%s %s)",
				err,
				name,
				name,
				cmd.Name(),
			)
		}
		return nil
	}
	r, err := s.Read(name)
	if err != nil {
		return err
	}
	phase := r.Phase
	r, err = s.Ready(ctx, r)
	if err != nil {
		return err
	}
	t.record = r
	if phase != worktree.PhaseReady {
		if err := s.Save(r); err != nil {
			return err
		}
	}
	if err = s.Supported(ctx, r.Path, "HEAD"); err != nil {
		return err
	}
	f := cmd.Root().PersistentFlags()
	if !f.Changed("config") {
		return f.Set("config", r.Config)
	}
	given, _ := f.GetString("config")
	given, err = filepath.Abs(given)
	if err != nil {
		return err
	}
	if given != r.Config {
		return fmt.Errorf("expected config %q", r.Config)
	}
	return nil
}

func (t *session) remap(r worktree.Record, req *docker.RunRequest) error {
	for i, m := range req.Mounts {
		for _, protected := range []string{worktree.ContainerGitDirectory, path.Join(req.WorkspaceDirectory, ".git")} {
			if worktree.Overlap(protected, m.Target) {
				return fmt.Errorf("mount target %q overlaps Git metadata", m.Target)
			}
		}
		if !worktree.Contains(t.store.Source, m.Source) {
			continue
		}
		rel, err := filepath.Rel(t.store.Source, m.Source)
		if err != nil {
			return err
		}
		dest := filepath.Join(r.Path, rel)
		real, err := filepath.EvalSymlinks(dest)
		if err != nil {
			return fmt.Errorf("mount %q: %w", m.Source, err)
		}
		if !worktree.Contains(r.Path, real) || worktree.Overlap(filepath.Join(r.Path, ".git"), real) {
			return fmt.Errorf("unsafe worktree mount %q", dest)
		}
		req.Mounts[i].Source = real
	}
	return nil
}

func (t *session) describe(cmd *cobra.Command, r worktree.Record) error {
	if _, err := fmt.Fprintf(
		cmd.ErrOrStderr(),
		"Worktree %s, branch %s, base %.12s, path %q. Git metadata is read-only; commit on the host.\n",
		r.Name,
		r.Branch,
		r.Base,
		r.Path,
	); err != nil {
		return err
	}
	if t.store.Dirty {
		if _, err := fmt.Fprintln(
			cmd.ErrOrStderr(),
			"Staged, unstaged and untracked source changes stay in the primary worktree.",
		); err != nil {
			return err
		}
	}
	return nil
}
