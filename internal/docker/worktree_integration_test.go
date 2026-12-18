//go:build integration

package docker

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/pixel365/gondon/internal/config"
	"github.com/pixel365/gondon/internal/worktree"
)

func TestIntegrationWorktreeGit(t *testing.T) {
	client := newSecurityTestClient(t)
	user := securityTestUser(t)
	image := buildSecurityTestImage(t, client, config.Image{Name: "alpine", Tag: "3.24"})
	source, private := securityTestDirectory(t), securityTestDirectory(t)
	tree := filepath.Join(private, "task tree")
	git := func(dir string, args ...string) string {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = dir
		for _, entry := range os.Environ() {
			if !strings.HasPrefix(strings.ToUpper(entry), "GIT_") {
				cmd.Env = append(cmd.Env, entry)
			}
		}
		cmd.Env = append(cmd.Env, "GIT_CONFIG_GLOBAL="+os.DevNull, "GIT_CONFIG_NOSYSTEM=1")
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, string(out))
		return string(out)
	}
	git(source, "init")
	git(
		source,
		"-c",
		"user.name=Tester",
		"-c",
		"user.email=test@example.invalid",
		"commit",
		"--allow-empty",
		"-m",
		"base",
	)
	git(source, "worktree", "add", "-b", "gondon/test", "--", tree, "HEAD")
	gitfile := filepath.Join(tree, ".git")
	original, err := os.ReadFile(gitfile)
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(tree, "tracked"), []byte("staged\n"), 0600))
	git(tree, "add", "--", "tracked")
	view, err := worktree.NewView(t.Context(), tree, private, "test")
	require.NoError(t, err)
	for _, mode := range []string{"normal", "proxy"} {
		t.Run(mode, func(t *testing.T) {
			var proxy *NetworkProxy
			if mode == "proxy" {
				proxy = newSecurityTestProxy(t)
			}
			var output bytes.Buffer
			err := client.Run(t.Context(), RunRequest{
				Command: []string{"sh", "-ec", `mkdir -p sub
cd sub
test "$(git rev-parse --show-toplevel)" = /workspace/test
test "$(git branch --show-current)" = gondon/test
test "$(git log -1 --format=%s)" = base
git diff --cached | grep -q '+staged'
git status --short
echo edit >> ../tracked
if git add ../tracked; then exit 1; fi`},
				Image:              image,
				User:               user,
				WorkingDirectory:   tree,
				WorkspaceDirectory: "/workspace/test",
				Input: bytes.NewReader(
					nil,
				),
				Output:         &output,
				StateDirectory: securityTestDirectory(t),
				NetworkProxy:   proxy,
				Mounts: []Mount{
					{Source: view.Directory, Target: worktree.ContainerGitDirectory, ReadOnly: true},
					{Source: view.Objects, Target: worktree.ContainerGitDirectory + "/objects", ReadOnly: true},
					{Source: view.Gitfile, Target: "/workspace/test/.git", ReadOnly: true},
				},
			})
			require.NoError(t, err, output.String())
		})
	}
	current, err := os.ReadFile(gitfile)
	require.NoError(t, err)
	require.Equal(t, original, current)
	require.Equal(t, "staged\n", git(tree, "show", ":tracked"))
	git(tree, "-c", "user.name=Tester", "-c", "user.email=test@example.invalid", "commit", "-m", "host commit")
}
