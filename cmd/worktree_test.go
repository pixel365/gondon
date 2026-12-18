package cmd

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pixel365/gondon/internal/docker"
)

const createFlag = "--worktree"

const taskCodex = "codex"

const taskAuth = "auth"

type taskDocker struct {
	availableDockerClient
	request docker.RunRequest
}

func (*taskDocker) EngineID(context.Context) (string, error)         { return "test-engine", nil }
func (*taskDocker) RunPresent(context.Context, string) (bool, error) { return false, nil }
func (d *taskDocker) Run(_ context.Context, r docker.RunRequest) error {
	d.request = r
	return os.WriteFile(filepath.Join(r.WorkingDirectory, "auth_test.go"), []byte("package auth\n"), 0600)
}
func TestWorktreeWorkflow(t *testing.T) {
	sandbox := t.TempDir()
	source := filepath.Join(sandbox, "проект с пробелами")
	require.NoError(t, os.Mkdir(source, 0700))
	t.Chdir(source)
	for _, key := range []string{"XDG_STATE_HOME", "XDG_CONFIG_HOME", "XDG_DATA_HOME", "HOME"} {
		t.Setenv(key, filepath.Join(sandbox, key))
	}
	git := func(dir string, args ...string) string {
		// #nosec G204 -- Test fixture commands run in the temporary repository.
		c := exec.CommandContext(
			t.Context(),
			"git",
			append([]string{"-c", "user.name=Tester", "-c", "user.email=test@example.invalid"}, args...)...)
		c.Dir = dir
		out, err := c.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	git(source, "init")
	cfg := filepath.Join(source, "other.yaml")
	require.NoError(t, os.WriteFile(cfg, []byte(validConfig), 0600))
	git(source, "add", ".")
	git(source, "commit", "-m", "base")
	require.NoError(t, os.WriteFile(cfg, []byte(validConfig+"# stage\n"), 0600))
	git(source, "add", "other.yaml")
	require.NoError(t, os.WriteFile(cfg, []byte(validConfig+"# disk\n"), 0600))
	require.NoError(t, os.WriteFile(".env", []byte("local"), 0600))
	index, err := os.ReadFile(".git/index")
	require.NoError(t, err)
	d := new(taskDocker)
	execute := func(args ...string) (string, error) {
		cmd := newRootCommand(func() (dockerClient, error) { return d, nil })
		var out bytes.Buffer
		cmd.SetOut(&out)
		cmd.SetErr(io.Discard)
		cmd.SetArgs(args)
		err := cmd.Execute()
		return out.String(), err
	}
	run := func(args ...string) string { out, err := execute(args...); require.NoError(t, err); return out }
	args := []string{"--", createFlag, "--help", "", "two words"}
	run(append([]string{"--config", cfg, "--worktree=auth", taskCodex}, args...)...)
	require.Equal(t, args, d.request.Command[len(d.request.Command)-len(args):])
	tree := strings.TrimSuffix(run("worktree", "path", taskAuth), "\n")
	require.Equal(t, tree, d.request.WorkingDirectory)
	require.NoFileExists(t, filepath.Join(tree, ".env"))
	// #nosec G304 -- Tree was returned by the fixture path command.
	b, err := os.ReadFile(filepath.Join(tree, "other.yaml"))
	require.NoError(t, err)
	require.Equal(t, validConfig, string(b))
	require.Contains(t, run("worktree", "list"), "modified")
	require.Contains(t, run("worktree", "diff", taskAuth), "auth_test.go")
	for _, provider := range []string{"claude", "opencode"} {
		run("--resume-worktree=auth", provider, "--help")
		require.Equal(t, tree, d.request.WorkingDirectory)
	}
	for _, args := range [][]string{
		{"--worktree=auth", taskCodex},
		{"--worktree=one", "--worktree=two", "claude"},
		{"--worktree=", taskCodex},
		{"--worktree=../x", taskCodex},
		{createFlag, "prepare"},
		{createFlag, taskAuth, taskCodex},
		{"worktree", "remove", taskAuth, "--dry-run"},
		{"worktree", "remove", taskAuth},
	} {
		_, err := execute(args...)
		require.Error(t, err, "%q", args)
	}
	git(tree, "add", "auth_test.go")
	git(tree, "commit", "-m", "host commit")
	require.Contains(t, run("worktree", "diff", taskAuth), "+package auth")
	run("worktree", "remove", taskAuth, "--dry-run")
	require.DirExists(t, tree)
	run("worktree", "remove", taskAuth)
	require.NoDirExists(t, tree)
	require.Equal(t, "host commit\n", git(source, "log", "-1", "--format=%s", "gondon/auth"))
	after, err := os.ReadFile(".git/index")
	require.NoError(t, err)
	require.Equal(t, index, after)
	run(createFlag, "--config", cfg, "claude")
	require.Contains(t, d.request.WorkingDirectory, "wt-")
}
