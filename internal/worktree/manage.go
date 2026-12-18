package worktree

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func (s Store) Supported(ctx context.Context, dir, oid string) error {
	if err := s.checkObjectStore(ctx, dir); err != nil {
		return err
	}
	if err := checkGitlinks(ctx, dir, oid); err != nil {
		return err
	}
	admin, err := value(ctx, dir, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return err
	}
	flags := []string{
		"MERGE_HEAD", "REBASE_HEAD", "CHERRY_PICK_HEAD", "REVERT_HEAD", "rebase-merge",
		"rebase-apply", "sequencer", "BISECT_START", "index.lock", "HEAD.lock",
	}
	for _, flag := range flags {
		if _, err := os.Lstat(filepath.Join(admin, flag)); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("unfinished Git operation: %s", flag)
		}
	}
	split, err := value(ctx, dir, "rev-parse", "--shared-index-path")
	if err != nil {
		return err
	}
	if split != "" {
		return fmt.Errorf("split index is unsupported")
	}
	conflicts, err := git(ctx, dir, "ls-files", "-u", "-z")
	if err != nil {
		return err
	}
	if len(conflicts) > 0 {
		return fmt.Errorf("unresolved index conflicts in %q", dir)
	}
	return nil
}

func (s Store) List(ctx context.Context, out io.Writer) error {
	entries, err := os.ReadDir(s.State)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	count := 0
	for _, e := range entries {
		name, ok := strings.CutSuffix(e.Name(), ".json")
		if !ok {
			continue
		}
		count++
		r, err := s.Read(name)
		if err != nil {
			if _, err := fmt.Fprintf(out, "%q needs inspection: %v\n", name, err); err != nil {
				return err
			}
			continue
		}
		if err := s.listOne(ctx, r, out); err != nil {
			return err
		}
	}
	if count == 0 {
		if _, err := fmt.Fprintln(out, "No managed worktrees. Create one with gondon --worktree codex."); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) Diff(ctx context.Context, r Record, out, diag io.Writer) error {
	if _, err := s.Ready(ctx, r); err != nil {
		return err
	}
	if r.Run != "" {
		if _, err := fmt.Fprintln(diag, "Active or interrupted run; files may be changing."); err != nil {
			return err
		}
	}
	patch, err := git(ctx, r.Path, "-c", "color.ui=false", "diff", "--no-ext-diff", "--no-textconv", r.Base, "--")
	if err != nil {
		return err
	}
	if _, err = out.Write(patch); err != nil {
		return err
	}
	status, err := git(ctx, r.Path, "status", "--porcelain=v1", "-z", "--untracked-files=all")
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintln(
		out,
		"Status (index / working tree; staged changes may differ from the patch):",
	); err != nil {
		return err
	}
	return printStatus(out, status)
}

func printStatus(out io.Writer, status []byte) error {
	entries := strings.Split(strings.TrimSuffix(string(status), "\x00"), "\x00")
	var untracked []string
	for i := 0; i < len(entries); i++ {
		e := entries[i]
		if len(e) < 3 {
			continue
		}
		if e[:2] == "??" {
			untracked = append(untracked, e[3:])
			continue
		}
		if _, err := fmt.Fprintf(out, "%s %q", e[:2], e[3:]); err != nil {
			return err
		}
		if strings.ContainsAny(e[:2], "RC") && i+1 < len(entries) {
			i++
			if _, err := fmt.Fprintf(out, " from %q", entries[i]); err != nil {
				return err
			}
		}
		if _, err := fmt.Fprintln(out); err != nil {
			return err
		}
	}
	if _, err := fmt.Fprintln(out, "Untracked files:"); err != nil {
		return err
	}
	for _, p := range untracked {
		if _, err := fmt.Fprintf(out, "%q\n", p); err != nil {
			return err
		}
	}
	return nil
}

func (s Store) removable(ctx context.Context, r Record) error {
	if err := s.Verify(ctx, r); err != nil {
		return err
	}
	cwd, err := os.Getwd()
	if err != nil {
		return err
	}
	cwd, err = Canonical(cwd)
	if err != nil {
		return err
	}
	if Contains(r.Path, cwd) {
		return fmt.Errorf("cannot remove worktree from inside %q", r.Path)
	}
	if err = s.Supported(ctx, r.Path, "HEAD"); err != nil {
		return err
	}
	status, err := git(
		ctx,
		r.Path,
		"status",
		"--porcelain=v1",
		"-z",
		"--untracked-files=all",
		"--ignored=matching",
		"--ignore-submodules=none",
	)
	if err != nil {
		return err
	}
	if len(status) > 0 {
		return fmt.Errorf(
			"worktree contains changes: %q; review with gondon worktree diff %s",
			bytes.SplitN(status, []byte{0}, 2)[0],
			r.Name,
		)
	}
	if err := checkIndexFlags(ctx, r.Path); err != nil {
		return err
	}
	if err := checkMounts(r.Path); err != nil {
		return err
	}
	return filepath.WalkDir(r.Path, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if strings.EqualFold(d.Name(), ".git") && p != filepath.Join(r.Path, ".git") {
			return fmt.Errorf("nested Git repository %q", p)
		}
		if d.Name() == "HEAD" {
			if _, err := os.Stat(filepath.Join(filepath.Dir(p), "objects")); err == nil {
				return fmt.Errorf("possible nested Git repository %q", p)
			}
		}
		return nil
	})
}

func (s Store) Remove(ctx context.Context, r Record, dry bool, out io.Writer) error {
	if _, err := fmt.Fprintf(out, "Remove %q; retain branch %s\n", r.Path, r.Branch); err != nil {
		return err
	}
	if r.Run != "" {
		return fmt.Errorf("unfinished run; verify the Docker engine before removal")
	}
	if r.Phase == phaseRemoving {
		if _, err := os.Lstat(r.Path); errors.Is(err, fs.ErrNotExist) {
			return s.finishRemoval(ctx, r, dry)
		}
	}
	if r.Phase != PhaseReady {
		ready, err := s.Ready(ctx, r)
		if err != nil {
			return err
		}
		r = ready
		if !dry {
			if err := s.Save(r); err != nil {
				return err
			}
		}
	}
	if err := s.removable(ctx, r); err != nil {
		return err
	}
	if dry {
		return nil
	}
	return s.removeCheckout(ctx, r)
}

func (s Store) removeCheckout(ctx context.Context, r Record) error {
	if err := s.removable(ctx, r); err != nil {
		return err
	}
	oid, err := value(ctx, r.Path, "rev-parse", "HEAD")
	if err != nil {
		return err
	}
	r.RemovalOID = oid
	r.Phase = phaseRemoving
	if err := s.Save(r); err != nil {
		return err
	}
	if _, err := git(ctx, s.Source, "worktree", "remove", "--", r.Path); err != nil {
		ready, verifyErr := s.Ready(ctx, r)
		if verifyErr == nil {
			return errors.Join(err, s.Save(ready))
		}
		return errors.Join(err, verifyErr)
	}
	return s.finishRemoval(ctx, r, false)
}

func (s Store) finishRemoval(ctx context.Context, r Record, dry bool) error {
	if _, err := os.Lstat(r.Path); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("removal incomplete for %q; inspect git worktree list --porcelain", r.Path)
	}
	list, err := git(ctx, s.Source, "worktree", "list", "--porcelain", "-z")
	if err != nil {
		return err
	}
	if bytes.Contains(list, []byte("worktree "+r.Path+"\x00")) {
		return fmt.Errorf("registration still present")
	}
	tip, err := value(ctx, s.Source, "rev-parse", "--verify", "refs/heads/"+r.Branch)
	if err != nil {
		return err
	}
	if tip != r.RemovalOID {
		return fmt.Errorf("retained branch changed during removal")
	}
	if _, err := os.Lstat(filepath.Join(s.Common, "worktrees", r.Registration)); !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("worktree registration %q still present or inaccessible", r.Registration)
	}
	if dry {
		return nil
	}
	return os.Remove(filepath.Join(s.State, r.Name+".json"))
}

func (s Store) checkObjectStore(ctx context.Context, dir string) error {
	for _, key := range []string{"core.sparseCheckout", "extensions.partialClone", "remote.*.promisor"} {
		args := []string{"config", "--get-regexp", "^" + strings.ToLower(key) + "$"}
		out, err := git(ctx, dir, args...)
		if err != nil {
			var exit interface{ ExitCode() int }
			if !errors.As(err, &exit) || exit.ExitCode() != 1 {
				return err
			}
			continue
		}
		if key == "core.sparseCheckout" && strings.HasSuffix(strings.TrimSpace(string(out)), " false") {
			continue
		}
		return fmt.Errorf("unsupported Git configuration %q", key)
	}
	objects := filepath.Join(s.Common, "objects")
	real, err := Canonical(objects)
	if err != nil || real != objects {
		return fmt.Errorf("unsafe object directory %q", objects)
	}
	for _, file := range []string{"objects/info/alternates", "objects/info/http-alternates"} {
		if _, err := os.Lstat(filepath.Join(s.Common, file)); !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("unsupported object alternates at %q", file)
		}
	}
	return nil
}

func checkGitlinks(ctx context.Context, dir, oid string) error {
	entries, err := git(ctx, dir, "ls-tree", "-rz", oid)
	if err != nil {
		return err
	}
	index, err := git(ctx, dir, "ls-files", "--stage", "-z")
	if err != nil {
		return err
	}
	for _, data := range [][]byte{entries, index} {
		for e := range bytes.SplitSeq(data, []byte{0}) {
			if bytes.HasPrefix(e, []byte("160000 ")) {
				return fmt.Errorf("submodules are unsupported")
			}
		}
	}
	return nil
}

func checkIndexFlags(ctx context.Context, dir string) error {
	files, err := git(ctx, dir, "ls-files", "-v", "-z")
	if err != nil {
		return err
	}
	for e := range bytes.SplitSeq(files, []byte{0}) {
		if len(e) > 0 && (e[0] == 'S' || e[0] >= 'a' && e[0] <= 'z') {
			return fmt.Errorf("hidden index flag: %q", e)
		}
	}
	return nil
}

func checkMounts(dir string) error {
	mounts, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		return fmt.Errorf("cannot verify nested mount points: %w", err)
	}
	for line := range strings.SplitSeq(string(mounts), "\n") {
		fields := strings.Fields(line)
		if len(fields) < 5 {
			continue
		}
		p := strings.NewReplacer(`\040`, " ", `\011`, "\t", `\012`, "\n", `\134`, "\\").Replace(fields[4])
		if Contains(dir, p) {
			return fmt.Errorf("nested mount %q", p)
		}
	}
	return nil
}

func (s Store) listOne(ctx context.Context, r Record, out io.Writer) error {
	var state string
	branch := r.Branch
	changed := "unknown"
	if err := s.Verify(ctx, r); err != nil {
		state = err.Error()
		if _, err := os.Lstat(r.Path); errors.Is(err, fs.ErrNotExist) {
			state = r.Phase + "; missing; inspect git worktree list --porcelain"
		}
	} else {
		head, err := value(ctx, r.Path, "rev-parse", "HEAD")
		status, statusErr := git(
			ctx,
			r.Path,
			"status",
			"--porcelain=v1",
			"-z",
			"--untracked-files=normal",
			"--ignored=matching",
		)
		switch {
		case err != nil || statusErr != nil:
			state = "needs inspection"
		case r.Run != "":
			state = "active or interrupted"
		case bytes.HasPrefix(status, []byte("!! ")):
			state = "ignored files"
		case len(status) > 0:
			state = "modified"
		default:
			state = "clean"
		}
		if err == nil {
			changed = strconv.FormatBool(head != r.Base)
		}
	}
	_, err := fmt.Fprintf(
		out,
		"%s %q base=%s path=%q state=%q HEAD-changed=%s\n",
		r.Name,
		branch,
		r.Base,
		r.Path,
		state,
		changed,
	)
	return err
}
