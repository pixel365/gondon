package worktree

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSourceAndRegistration(t *testing.T) {
	s, r := fixture(t)
	ctx := t.Context()
	run := func(dir string, args ...string) { _, err := git(ctx, dir, args...); require.NoError(t, err) }
	t.Chdir(r.Path)
	_, err := Open(ctx, true)
	require.ErrorContains(t, err, s.Source)
	management, err := Open(ctx, false)
	require.NoError(t, err)
	require.Equal(t, s.ID, management.ID)
	t.Chdir(s.Source)
	sub := filepath.Join(s.Source, "sub")
	require.NoError(t, os.Mkdir(sub, 0700))
	t.Chdir(sub)
	_, err = Open(ctx, true)
	require.ErrorContains(t, err, s.Source)
	t.Chdir(s.Source)
	run(s.Source, "switch", "--detach", s.Base)
	fresh, err := Open(ctx, true)
	require.NoError(t, err)
	require.Equal(t, s.Base, fresh.Base)
	run(s.Source, "branch", "gondon/foreign")
	require.ErrorContains(t, s.Available(ctx, "foreign"), "different")
	run(r.Path, "switch", "--detach")
	require.Error(t, s.Verify(ctx, r))
	run(r.Path, "switch", r.Branch)
	require.NoError(t, s.Verify(ctx, r))
	run(s.Source, "worktree", "move", r.Path, r.Path+"-moved")
	require.Error(t, s.Verify(ctx, r))
	var list bytes.Buffer
	require.NoError(t, s.List(ctx, &list))
	require.Contains(t, list.String(), "missing")
	require.Error(t, s.Remove(ctx, r, false, io.Discard))
	require.DirExists(t, r.Path+"-moved")
}

func TestUnsupportedGitConfigurations(t *testing.T) {
	for _, key := range []string{"sparse", "partial", "alternates", "split", "gitlink"} {
		t.Run(key, func(t *testing.T) {
			s, r := fixture(t)
			ctx := t.Context()
			run := func(args ...string) { _, err := git(ctx, r.Path, args...); require.NoError(t, err) }
			switch key {
			case "sparse":
				run("sparse-checkout", "init", "--cone")
			case "partial":
				run("config", "remote.origin.promisor", "true")
			case "alternates":
				require.NoError(
					t,
					os.WriteFile(filepath.Join(s.Common, "objects", "info", "alternates"), []byte(t.TempDir()), 0600),
				)
			case "split":
				run("update-index", "--split-index")
			case "gitlink":
				run("update-index", "--add", "--cacheinfo", "160000,"+r.Base+",module")
			}
			require.Error(t, s.Supported(ctx, r.Path, "HEAD"))
		})
	}
}
func TestDamagedRecords(t *testing.T) {
	s, r := fixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(s.State, "broken.json"), []byte("{"), 0600))
	r.Phase = phaseCreating
	r.DirectoryID = "" // Older interrupted creations have no durable proof of ownership.
	require.NoError(t, s.Save(r))
	var out bytes.Buffer
	require.NoError(t, s.List(t.Context(), &out))
	require.Contains(t, out.String(), phaseCreating)
	require.Contains(t, out.String(), "broken")
	require.Error(t, s.Remove(t.Context(), r, false, io.Discard))
}
func TestInterruptedRemoval(t *testing.T) {
	s, r := fixture(t)
	r.Phase = phaseRemoving
	r.RemovalOID = r.Base
	require.NoError(t, s.Save(r))
	ctx := t.Context()
	require.NoError(t, s.Remove(ctx, r, true, io.Discard))
	saved, err := s.Read(r.Name)
	require.NoError(t, err)
	require.Equal(t, phaseRemoving, saved.Phase)
	_, err = git(ctx, s.Source, "worktree", "remove", "--", r.Path)
	require.NoError(t, err)
	require.NoError(t, s.Remove(ctx, r, true, io.Discard))
	_, err = s.Read(r.Name)
	require.NoError(t, err)
	require.NoError(t, s.Remove(ctx, r, false, io.Discard))
	_, err = s.Read(r.Name)
	require.ErrorIs(t, err, os.ErrNotExist)
}
func TestInvalidNames(t *testing.T) {
	names := []string{"", "../escape", "a/b", "a.b", "-one", "UPPER", "com1", "nul", "aux", strings.Repeat("x", 49)}
	for _, name := range names {
		require.Error(t, ValidateName(name))
	}
	require.NoError(t, ValidateName(strings.Repeat("x", 48)))
}

func TestRecoverIntactCheckout(t *testing.T) {
	s, r := fixture(t)
	for _, phase := range []string{phaseCreating, phaseRemoving} {
		t.Run(phase, func(t *testing.T) {
			pending := r
			pending.Phase = phase
			if phase == phaseCreating {
				pending.Registration = ""
			}
			recovered, err := s.Ready(t.Context(), pending)
			require.NoError(t, err)
			require.Equal(t, r, recovered)

			pending.DirectoryID = "replaced"
			_, err = s.Ready(t.Context(), pending)
			require.Error(t, err)
		})
	}
}

func TestListShowsIgnoredFiles(t *testing.T) {
	s, r := fixture(t)
	require.NoError(t, os.WriteFile(filepath.Join(r.Path, "ignored"), nil, 0o600))
	var out bytes.Buffer
	require.NoError(t, s.List(t.Context(), &out))
	require.Contains(t, out.String(), `state="ignored files"`)
}
