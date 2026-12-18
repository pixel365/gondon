package worktree

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"
)

const symlinkCase = "symlink"
const staged = "staged"

func fixture(t *testing.T) (Store, Record) {
	t.Helper()
	source := t.TempDir()
	t.Chdir(source)
	for _, key := range []string{"XDG_STATE_HOME", "XDG_DATA_HOME", "HOME"} {
		t.Setenv(key, t.TempDir())
	}
	ctx := t.Context()
	_, err := git(ctx, source, "init")
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(".gitignore", []byte("ignored\n"), 0600))
	require.NoError(t, os.WriteFile("tracked", []byte("base\n"), 0600))
	_, err = git(ctx, source, "add", ".")
	require.NoError(t, err)
	_, err = git(ctx, source, "-c", "user.name=Tester", "-c", "user.email=test@example.invalid", "commit", "-m", "base")
	require.NoError(t, err)
	s, err := Open(ctx, true)
	require.NoError(t, err)
	lock, err := s.Lock("task")
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, lock.Close()) })
	r, err := s.Create(ctx, "task", filepath.Join(source, "config"))
	require.NoError(t, err)
	return s, r
}
func TestRemovalBlockers(t *testing.T) {
	for _, scenario := range []string{
		staged, "unstaged", "untracked", "ignored", "skip-worktree", "assume-unchanged",
		"nested", "git-lock", "git-operation", "registration-lock", "inside", "unfinished", symlinkCase,
	} {
		t.Run(scenario, func(t *testing.T) {
			s, r := fixture(t)
			ctx := t.Context()
			write := func(p string) { require.NoError(t, os.WriteFile(p, []byte("modified"), 0600)) }
			run := func(args ...string) { _, err := git(ctx, r.Path, args...); require.NoError(t, err) }
			switch scenario {
			case staged, "unstaged":
				write(filepath.Join(r.Path, "tracked"))
				if scenario == staged {
					run("add", "tracked")
				}
			case "ignored", "untracked":
				write(filepath.Join(r.Path, scenario))
			case "skip-worktree", "assume-unchanged":
				run("update-index", "--"+scenario, "--", "tracked")
				write(filepath.Join(r.Path, "tracked"))
			case "nested":
				run("init", "nested")
			case "git-lock":
				write(filepath.Join(s.Common, "worktrees", r.Registration, "index.lock"))
			case "git-operation":
				write(filepath.Join(s.Common, "worktrees", r.Registration, "MERGE_HEAD"))
			case "registration-lock":
				run("worktree", "lock", r.Path)
			case "inside":
				t.Chdir(r.Path)
			case "unfinished":
				r.Run = "interrupted"
			case symlinkCase:
				outside := t.TempDir()
				write(filepath.Join(outside, "control"))
				require.NoError(t, os.Rename(r.Path, r.Path+"-moved"))
				require.NoError(t, os.Symlink(outside, r.Path))
			}
			for _, dry := range []bool{true, false} {
				require.Error(t, s.Remove(ctx, r, dry, io.Discard))
				info, statErr := os.Stat(r.Path)
				require.NoError(t, statErr)
				require.True(t, info.IsDir())
				if scenario == symlinkCase {
					require.FileExists(t, filepath.Join(r.Path, "control"))
				}
				_, err := s.Read(r.Name)
				require.NoError(t, err)
			}
		})
	}
}
func TestTaskLocks(t *testing.T) {
	s, _ := fixture(t)
	_, err := s.Lock("task")
	require.ErrorContains(t, err, "busy")
	lock, err := s.Lock("other")
	require.NoError(t, err)
	require.NoError(t, lock.Close())
}
func TestGitEnvironment(t *testing.T) {
	s, r := fixture(t)
	t.Setenv("GIT_DIR", s.Common)
	t.Setenv("GIT_WORK_TREE", s.Source)
	t.Setenv("GIT_INDEX_FILE", filepath.Join(s.Source, "bogus"))
	ref, err := value(context.Background(), r.Path, "branch", "--show-current")
	require.NoError(t, err)
	require.Equal(t, r.Branch, ref)
}
