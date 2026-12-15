package commandconfig

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/pixel365/gondon/internal/config"
	"github.com/pixel365/gondon/internal/provider"
)

const (
	imageConfig        = "version: 1\nimage:\n  name: example/image\n  tag: latest\n"
	supportedProviders = "supported providers: claude, codex, opencode"
)

type testProvider struct{ name string }

func (provider testProvider) Name() string {
	return provider.name
}

func (testProvider) BuildRecipe(config.Image) (provider.BuildRecipe, error) {
	return provider.BuildRecipe{}, nil
}

func (testProvider) Command([]string, []config.Mount) ([]string, error) {
	return nil, nil
}

func TestLoadWithPathAppliesGlobalDefaults(t *testing.T) {
	for _, fileName := range []string{".gondon.yaml", ".gondon.yml", ".agbx.yaml", "selected.yaml"} {
		t.Run(fileName, func(t *testing.T) {
			userDirectory := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", userDirectory)
			t.Setenv("HOME", userDirectory)
			t.Setenv("AppData", userDirectory)
			userConfigDirectory, err := os.UserConfigDir()
			require.NoError(t, err)
			globalDirectory := filepath.Join(userConfigDirectory, "gondon")
			require.NoError(t, os.MkdirAll(globalDirectory, 0o700))
			require.NoError(t, os.WriteFile(filepath.Join(globalDirectory, "config.yaml"), []byte(`providers:
  claude:
    env: [GLOBAL_KEY]
  codex:
    env: [CODEX_KEY]
`), 0o600))
			directory := t.TempDir()
			filePath := filepath.Join(directory, fileName)
			require.NoError(t, os.WriteFile(filePath, []byte(imageConfig+`providers:
  claude:
    env: [LOCAL_KEY]
`), 0o600))
			cmd := newConfigFlagCommand()
			if fileName == "selected.yaml" {
				require.NoError(t, cmd.PersistentFlags().Set(configFlag, filePath))
			} else {
				t.Chdir(directory)
			}

			loaded, err := LoadWithPath(cmd, newTestProviders(t))

			require.NoError(t, err)
			assert.Equal(t, filePath, loaded.FilePath)
			assert.Equal(t, []string{"LOCAL_KEY"}, loaded.Configuration.Providers["claude"].Env)
			assert.Equal(t, []string{"CODEX_KEY"}, loaded.Configuration.Providers["codex"].Env)
		})
	}
}

func TestLoadWithPathRejectsUnsupportedProviders(t *testing.T) {
	testCases := []struct {
		name     string
		contents string
		want     string
	}{
		{
			name:     "single provider",
			contents: "providers:\n  cluade:\n    env: [API_KEY]\n",
			want:     `config provider "cluade" is not supported; ` + supportedProviders,
		},
		{
			name:     "several providers",
			contents: "providers:\n  opencodee: {}\n  cluade: {}\n",
			want:     `config providers "cluade", "opencodee" are not supported; ` + supportedProviders,
		},
		{
			name:     "cleared section",
			contents: "providers:\n  codex: null\n  gemini: null\n",
			want:     `config provider "gemini" is not supported; ` + supportedProviders,
		},
	}
	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			directory := t.TempDir()
			t.Setenv("XDG_CONFIG_HOME", directory)
			t.Setenv("HOME", directory)
			require.NoError(t, os.WriteFile(
				filepath.Join(directory, ".gondon.yaml"), []byte(imageConfig+testCase.contents), 0o600,
			))
			t.Chdir(directory)
			cmd := newConfigFlagCommand()

			loaded, err := LoadWithPath(cmd, newTestProviders(t))

			require.EqualError(t, err, testCase.want)
			assert.Equal(t, LoadedConfig{}, loaded)
		})
	}
}

func newConfigFlagCommand() *cobra.Command {
	cmd := &cobra.Command{Use: "gondon"}
	cmd.PersistentFlags().String(configFlag, "", "")

	return cmd
}

func newTestProviders(t *testing.T) *provider.Registry {
	t.Helper()

	providers := provider.NewRegistry()
	for _, name := range []string{"claude", "codex", "opencode"} {
		require.NoError(t, providers.Register(testProvider{name: name}))
	}

	return providers
}
